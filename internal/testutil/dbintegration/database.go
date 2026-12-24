//go:build integration || ci

// Package dbintegration provisions scoped test data on explicitly selected databases.
package dbintegration

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Mongo(t *testing.T) *mongo.Database {
	t.Helper()
	uri := os.Getenv("BEANQ_TEST_MONGO_URI")
	if uri == "" {
		t.Fatal("BEANQ_TEST_MONGO_URI is required; run make test-integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetBSONOptions(&options.BSONOptions{DefaultDocumentM: true}))
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("beanq_security_it_" + rand.Text())
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := db.Drop(cleanup); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(cleanup); err != nil {
			t.Error(err)
		}
	})
	if err := client.Ping(ctx, nil); err != nil {
		t.Fatal(err)
	}
	return db
}

func Redis(t *testing.T) (*redis.Client, string) {
	t.Helper()
	addr := os.Getenv("BEANQ_TEST_REDIS_ADDR")
	if addr == "" {
		t.Fatal("BEANQ_TEST_REDIS_ADDR is required; run make test-integration")
	}
	client := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("BEANQ_REDIS_PASSWORD")})
	prefix := "beanq_security_it:" + rand.Text()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var cursor uint64
		for {
			keys, next, err := client.Scan(ctx, cursor, prefix+":*", 100).Result()
			if err != nil {
				t.Error(err)
				break
			}
			if len(keys) > 0 {
				if err := client.Del(ctx, keys...).Err(); err != nil {
					t.Error(err)
					break
				}
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	return client, prefix
}

// ApplyMongoCommand loads the repository's real collection validator, rather
// than a simplified approximation in a test fixture.
func ApplyMongoCommand(t *testing.T, db *mongo.Database, filename string) {
	t.Helper()
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var commands []json.RawMessage
	if err := json.Unmarshal(raw, &commands); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, raw := range commands {
		var command bson.D
		if err := bson.UnmarshalExtJSON(raw, false, &command); err != nil {
			t.Fatal(err)
		}
		if err := db.RunCommand(ctx, command).Err(); err != nil {
			t.Fatal(err)
		}
	}
}
