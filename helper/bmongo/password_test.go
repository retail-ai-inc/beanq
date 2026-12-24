package bmongo

import (
	"context"
	"testing"

	mtest "github.com/retail-ai-inc/beanq/v4/internal/testutil/mongotest"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCheckPassword(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("query excludes supplied password and requires active account without role lookup", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch,
			bson.D{{Key: "passwordHash", Value: testPasswordHash(t, "secret")}}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err != nil || !valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
		command := mt.GetStartedEvent().Command
		filter := command.Lookup("filter").Document()
		if filter.Lookup("account").Document().Lookup("$eq").StringValue() != "user@example.com" ||
			filter.Lookup("active").Int32() != 1 {
			mt.Fatal(filter)
		}
		if _, err := filter.LookupErr("password"); err == nil {
			mt.Fatal("supplied password must not be part of the database query")
		}
		projection := command.Lookup("projection").Document()
		if projection.Lookup("passwordHash").Int32() != 1 || projection.Lookup("_id").Int32() != 0 {
			mt.Fatal(projection)
		}
		if mt.GetStartedEvent() != nil {
			mt.Fatal("password check performed additional queries")
		}
	})
	for _, tc := range []struct {
		name     string
		stored   string
		supplied string
		want     bool
	}{
		{"incorrect password", "secret", "wrong", false},
		{"different length password", "secret", "secret-extra", false},
		{"empty stored password", "", "secret", false},
		{"special characters remain valid", `p$'{}\中文`, `p$'{}\中文`, true},
		{"operator-like password is literal", `{"$ne":null}`, `{"$ne":null}`, true},
		{"operator-like password cannot bypass verification", "secret", `{"$ne":null}`, false},
	} {
		mt.Run(tc.name, func(mt *mtest.T) {
			store := &BMongo{database: mt.DB, managerCollection: "managers"}
			mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch,
				bson.D{{Key: "passwordHash", Value: testPasswordHash(t, tc.stored)}}))
			valid, err := store.CheckPassword(context.Background(), "user@example.com", tc.supplied)
			if err != nil || valid != tc.want {
				mt.Fatalf("valid=%v err=%v want=%v", valid, err, tc.want)
			}
		})
	}
	mt.Run("missing or inactive account", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err != nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
	mt.Run("missing stored password", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch,
			bson.D{{Key: "_id", Value: "user-id"}}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err != nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
	mt.Run("storage failure", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err == nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
}

func TestCheckPasswordRejectsInvalidInputBeforeQuery(t *testing.T) {
	for _, tc := range []struct{ account, password string }{
		{"user@example.com", ""},
		{"", "secret"},
		{"not-an-email", "secret"},
		{`{"$ne":null}`, "secret"},
	} {
		// No database is configured: invalid input must return before accessing it.
		valid, err := (&BMongo{}).CheckPassword(context.Background(), tc.account, tc.password)
		if valid || err != nil {
			t.Fatalf("account=%q: valid=%v err=%v", tc.account, valid, err)
		}
	}
}

func testPasswordHash(t *testing.T, password string) string {
	t.Helper()
	if password == "" {
		return ""
	}
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}
