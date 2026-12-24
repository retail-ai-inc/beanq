package bmongo

import (
	"context"
	"strings"
	"testing"

	mtest "github.com/retail-ai-inc/beanq/v4/internal/testutil/mongotest"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

func TestPasswordWritesOnlyStoreSaltedHashes(t *testing.T) {
	mt := mtest.New(t)
	for _, operation := range []string{"add", "edit"} {
		mt.Run(operation, func(mt *mtest.T) {
			store := &BMongo{database: mt.DB, managerCollection: "managers"}
			password := "a-new-private-password"
			mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}})
			if operation == "add" {
				u := &User{Account: "user@example.com", Password: password, Type: "normal"}
				if err := store.AddUser(context.Background(), u); err != nil {
					mt.Fatal(err)
				}
				if u.Password != password || u.PasswordHash != "" {
					mt.Fatal("caller input mutated")
				}
			} else {
				if _, err := store.EditUser(context.Background(), bson.NewObjectID().Hex(), map[string]any{"password": &password}); err != nil {
					mt.Fatal(err)
				}
			}
			command := mt.GetStartedEvent().Command
			var record bson.Raw
			if operation == "add" {
				record = command.Lookup("documents").Array().Index(0).Document()
			} else {
				record = command.Lookup("updates").Array().Index(0).Document().Lookup("u").Document().Lookup("$set").Document()
			}
			if record.Lookup("password").StringValue() != "" {
				mt.Fatal("plaintext password retained")
			}
			hash := record.Lookup("passwordHash").StringValue()
			if !passwordMatches(hash, password) || record.Lookup("credentialVersion").StringValue() == "" {
				mt.Fatal("missing hash or credential version")
			}
			cost, err := bcrypt.Cost([]byte(hash))
			if err != nil || cost < bcrypt.DefaultCost {
				mt.Fatal("inadequate bcrypt work factor")
			}
		})
	}
	first, second := testPasswordHash(t, "same password"), testPasswordHash(t, "same password")
	if first == second {
		t.Fatal("password hashes reused a salt")
	}
}

func TestPlaintextCredentialCannotAuthenticate(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("legacy plaintext is not a hash", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch, bson.D{{Key: "password", Value: "legacy-password"}}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "legacy-password")
		if err != nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
}

func TestCredentialMigrationRemovesPlaintextWithCompareAndSet(t *testing.T) {
	mt := mtest.New(t)
	for _, password := range []string{"old-secret", strings.Repeat("x", 73)} {
		mt.Run("legacy credential", func(mt *mtest.T) {
			store := &BMongo{database: mt.DB, managerCollection: "managers"}
			id := bson.NewObjectID()
			mt.AddMockResponses(
				mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch, bson.D{{Key: "_id", Value: id}, {Key: "password", Value: password}}),
				bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}},
			)
			if err := store.MigrateCredentials(context.Background()); err != nil {
				mt.Fatal(err)
			}
			events := mt.GetAllStartedEvents()
			update := events[1].Command.Lookup("updates").Array().Index(0).Document()
			filter := update.Lookup("q").Document()
			if filter.Lookup("_id").ObjectID() != id || filter.Lookup("password").StringValue() != password {
				mt.Fatal("migration did not protect against concurrent password changes")
			}
			values := update.Lookup("u").Document().Lookup("$set").Document()
			if values.Lookup("password").StringValue() != "" {
				mt.Fatal("plaintext retained")
			}
			hash := values.Lookup("passwordHash").StringValue()
			if len(password) <= 72 && !passwordMatches(hash, password) {
				mt.Fatal("legacy password not migrated")
			}
			if len(password) > 72 && hash != "" {
				mt.Fatal("oversized legacy password was truncated")
			}
		})
	}
}

func TestLoginQueryExcludesPasswordAndGoogleAccounts(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("wrong password stops before role lookup", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch, bson.D{{Key: "passwordHash", Value: testPasswordHash(t, "correct")}}))
		u, err := store.CheckUser(context.Background(), "user@example.com", "wrong")
		if err != nil || u != nil {
			mt.Fatalf("user=%v err=%v", u, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 1 {
			mt.Fatal("unexpected role lookup")
		}
		filter := events[0].Command.Lookup("filter").Document()
		if _, err := filter.LookupErr("password"); err == nil {
			mt.Fatal("password in query")
		}
		if filter.Lookup("type").StringValue() != "normal" {
			mt.Fatal("provider account can use local login")
		}
	})
}

func TestGoogleLookupRequiresEnrolledProviderID(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("matching email is insufficient", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch))
		_, _ = store.CheckGoogleUser(context.Background(), "user@example.com", "provider-id")
		filter := mt.GetStartedEvent().Command.Lookup("filter").Document()
		if filter.Lookup("googleId").StringValue() != "provider-id" || filter.Lookup("type").StringValue() != "google" || filter.Lookup("active").Int32() != 1 {
			mt.Fatal("provider identity is not enforced")
		}
	})
}

func TestAccountUniquenessIsEnforced(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("unique account index", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}})
		if err := store.EnsureAccountIndex(context.Background()); err != nil {
			mt.Fatal(err)
		}
		index := mt.GetStartedEvent().Command.Lookup("indexes").Array().Index(0).Document()
		if !index.Lookup("unique").Boolean() || index.Lookup("key").Document().Lookup("account").Int32() != 1 {
			mt.Fatal("missing unique account constraint")
		}
	})
	mt.Run("duplicates stop startup", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 11000, Message: "duplicate accounts"}))
		if err := store.EnsureAccountIndex(context.Background()); err == nil {
			mt.Fatal("duplicate account names ignored")
		}
	})
}

func TestClearingRoleRevokesExistingSessions(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("empty role rotates credential version", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		role := ""
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}})
		if _, err := store.EditUser(context.Background(), bson.NewObjectID().Hex(), map[string]any{"roleId": &role}); err != nil {
			mt.Fatal(err)
		}
		values := mt.GetStartedEvent().Command.Lookup("updates").Array().Index(0).Document().Lookup("u").Document().Lookup("$set").Document()
		if values.Lookup("roleId").StringValue() != "" {
			mt.Fatal("role was not cleared")
		}
		version, err := values.LookupErr("credentialVersion")
		if err != nil || version.StringValue() == "" {
			mt.Fatal("clearing a role did not rotate the session version")
		}
	})
}
