//go:build integration || ci

package mongodb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoV2MigrationIntegration(t *testing.T) {
	uri := os.Getenv("BEANQ_TEST_MONGO_URI")
	if uri == "" {
		t.Fatal("BEANQ_TEST_MONGO_URI is required; run make test-integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("beanq_v2_migration_test_%d", time.Now().UnixNano())
	db := client.Database(name)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Drop(cleanupCtx); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(cleanupCtx); err != nil {
			t.Error(err)
		}
	})
	if err := client.Ping(ctx, nil); err != nil {
		t.Fatal(err)
	}
	cfg := &Config{DatabaseName: name, Locking: Locking{Enabled: true}}
	driver, err := WithInstance(client, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.SetVersion(7, true); err != nil {
		t.Fatal(err)
	}
	reopened, err := WithInstance(client, &Config{DatabaseName: name})
	if err != nil {
		t.Fatal(err)
	}
	if v, dirty, err := reopened.Version(); err != nil || v != 7 || !dirty {
		t.Fatalf("existing version state lost: %d %v %v", v, dirty, err)
	}
	if err := driver.SetVersion(-1, false); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "1_events.up.json"), []byte(
		`[{"create":"events"},{"insert":"events","documents":[{"_id":{"$oid":"507f1f77bcf86cd799439011"},"value":42}]}]`,
	), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "1_events.down.json"), []byte(`[{"drop":"events"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	src, err := source.Open("file://" + filepath.ToSlash(dir))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := src.Close(); err != nil {
			t.Error(err)
		}
	})
	mig, err := migrate.NewWithInstance("file", src, "beanq_mongo", driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(); err != nil {
		t.Fatal(err)
	}
	if v, dirty, err := mig.Version(); err != nil || v != 1 || dirty {
		t.Fatalf("%d %v %v", v, dirty, err)
	}
	id, _ := bson.ObjectIDFromHex("507f1f77bcf86cd799439011")
	if err := db.Collection("events").FindOne(ctx, bson.M{"_id": id}).Err(); err != nil {
		t.Fatal(err)
	}
	if err := mig.Down(); err != nil {
		t.Fatal(err)
	}
	names, err := db.ListCollectionNames(ctx, bson.M{"name": "events"})
	if err != nil || len(names) != 0 {
		t.Fatalf("down did not drop events: %v %v", names, err)
	}
	if err := driver.Run(strings.NewReader(`[{"create":"events"},{"invalidMigrationCommand":1}]`)); err == nil {
		t.Fatal("server migration error was ignored")
	}
}
