//go:build integration

package bredis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// An isolated real-Redis check for the owner-fenced Lua operations. Opt in with
// BEANQ_REMOTE_TEST_REDIS_ADDR; no existing application keys are touched.
func TestRemoteStreamLuaIntegration(t *testing.T) {
	addr := os.Getenv("BEANQ_REMOTE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set BEANQ_REMOTE_TEST_REDIS_ADDR to run real Redis lease checks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("BEANQ_REMOTE_TEST_REDIS_PASSWORD")})
	defer r.Close()
	key := "beanq:remote-test:" + time.Now().Format("20060102150405.000000000")
	defer r.Del(context.Background(), key)
	id, err := r.XAdd(ctx, &redis.XAddArgs{Stream: key, Values: map[string]any{"payload": "x"}}).Result()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.XGroupCreate(ctx, key, "g", "0").Err(); err != nil {
		t.Fatal(err)
	}
	if err := r.XReadGroup(ctx, &redis.XReadGroupArgs{Group: "g", Consumer: "reader", Streams: []string{key, ">"}, Count: 1}).Err(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		script *redis.Script
		args   []any
		want   int64
	}{
		{acquireRemoteStream, []any{"g", "reader", id, "attempt-a"}, 1},
		{renewRemoteStream, []any{"g", "attempt-a", id}, 1},
		{acquireRemoteStream, []any{"g", "attempt-a", id, "attempt-b"}, 1},
		{renewRemoteStream, []any{"g", "attempt-a", id}, 0},
		{ackRemoteStream, []any{"g", "attempt-a", id}, 0},
		{ackRemoteStream, []any{"g", "attempt-b", id}, 1},
		{ackRemoteStream, []any{"g", "attempt-b", id}, 0},
	} {
		n, err := test.script.Run(ctx, r, []string{key}, test.args...).Int64()
		if err != nil || n != test.want {
			t.Fatalf("script=%s got=%d want=%d err=%v", test.script.Hash(), n, test.want, err)
		}
	}
}
