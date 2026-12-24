//go:build integration || ci

package bmongo

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/retail-ai-inc/beanq/v4/internal/testutil/dbintegration"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestPasswordMigrationMongoIntegration(t *testing.T) {
	db := dbintegration.Mongo(t)
	dbintegration.ApplyMongoCommand(t, db, "../../migrations/mongo/20260108003_beanq.managers.up.json")
	store := &BMongo{database: db, managerCollection: "managers", roleCollection: "roles"}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	roleID := bson.NewObjectID()
	if _, err := db.Collection("roles").InsertOne(ctx, bson.M{"_id": roleID, "roles": bson.A{int32(22)}}); err != nil {
		t.Fatal(err)
	}
	fixtures := []struct{ account, password string }{{"legacy@example.com", "old-secret"}, {"oversized@example.com", strings.Repeat("x", 73)}}
	for _, fixture := range fixtures {
		record := User{Account: fixture.account, Password: fixture.password, Type: "normal", Active: 1, RoleId: roleID.Hex(), CreateAt: time.Now(), UpdateAt: time.Now()}
		if _, err := db.Collection("managers").InsertOne(ctx, record); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.EnsureAccountIndex(ctx); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := store.MigrateCredentials(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	before := map[string]User{}
	for _, fixture := range fixtures {
		var record User
		if err := db.Collection("managers").FindOne(ctx, bson.M{"account": fixture.account}).Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record.Password != "" || record.CredentialVersion == "" {
			t.Fatal("plaintext retained or credential version missing")
		}
		if len(fixture.password) <= 72 && !passwordMatches(record.PasswordHash, fixture.password) {
			t.Fatal("migrated password cannot be verified")
		}
		if len(fixture.password) > 72 && record.PasswordHash != "" {
			t.Fatal("oversized password was truncated")
		}
		before[fixture.account] = record
	}
	if err := store.MigrateCredentials(ctx); err != nil {
		t.Fatal(err)
	}
	for account, old := range before {
		var record User
		if err := db.Collection("managers").FindOne(ctx, bson.M{"account": account}).Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record.PasswordHash != old.PasswordHash || record.CredentialVersion != old.CredentialVersion {
			t.Fatal("repeated migration changed an existing credential")
		}
	}
	user, err := store.CheckUser(ctx, "legacy@example.com", "old-secret")
	if err != nil || user == nil || user.ID.IsZero() {
		t.Fatalf("migrated login failed: %v", err)
	}
	newPassword := "replacement-private-password"
	if count, err := store.EditUser(ctx, user.ID.Hex(), map[string]any{"password": &newPassword}); err != nil || count != 1 {
		t.Fatalf("password reset failed: %d %v", count, err)
	}
	if valid, err := store.CheckPassword(ctx, user.Account, "old-secret"); err != nil || valid {
		t.Fatal("old password remained valid", err)
	}
	if valid, err := store.CheckPassword(ctx, user.Account, newPassword); err != nil || !valid {
		t.Fatal("replacement password failed", err)
	}
	snapshot, err := store.ActiveAccount(ctx, user.Account)
	if err != nil || snapshot.CredentialVersion == user.CredentialVersion {
		t.Fatal("password reset did not rotate the credential version", err)
	}
	if err := store.AddUser(ctx, &User{Account: user.Account, Password: newPassword, Type: "normal"}); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("duplicate account was accepted: %v", err)
	}
}
