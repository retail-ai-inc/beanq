//go:build integration || ci

package auth

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/internal/testutil/dbintegration"
)

func TestRedisSessionRevocationIntegration(t *testing.T) {
	firstClient, prefix := dbintegration.Redis(t)
	secondClient, _ := dbintegration.Redis(t)
	first := NewManager(managerConfig(), NewRedisBackend(firstClient, prefix))
	second := NewManager(managerConfig(), NewRedisBackend(secondClient, prefix))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	token, expires, err := first.Issue(ctx, first.RootSubject(), 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	session, err := second.Authenticate(ctx, token)
	if err != nil {
		t.Fatal("second instance could not authenticate the session", err)
	}
	backend := first.Backend.(*RedisBackend)
	ttl, err := firstClient.PTTL(ctx, backend.key("session", session.ID)).Result()
	if err != nil || ttl <= 0 || ttl > time.Hour || time.Until(expires) > time.Hour {
		t.Fatal("session TTL is not bounded by server policy", ttl, err)
	}
	if err := second.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Authenticate(ctx, token); !errors.Is(err, ErrSession) {
		t.Fatal("revoked session was accepted by another instance", err)
	}
	token, _, err = first.Issue(ctx, first.RootSubject(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	opts := *secondClient.Options()
	unavailable := redis.NewClient(&opts)
	if err := unavailable.Close(); err != nil {
		t.Fatal(err)
	}
	second.Backend = NewRedisBackend(unavailable, prefix)
	if _, err := second.Authenticate(ctx, token); !errors.Is(err, ErrSessionStorage) {
		t.Fatal("unavailable session storage did not fail closed", err)
	}
	if err := second.Revoke(ctx, token); !errors.Is(err, ErrSessionStorage) {
		t.Fatal("revocation falsely succeeded during storage failure", err)
	}
	if err := first.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
}

func TestRedisAuthenticationBudgetIntegration(t *testing.T) {
	first, prefix := dbintegration.Redis(t)
	second, _ := dbintegration.Redis(t)
	backends := []*RedisBackend{NewRedisBackend(first, prefix), NewRedisBackend(second, prefix)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const key = "shared-account"
	var count atomic.Int32
	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			allowed, err := backends[i%2].Allow(ctx, key, 10, time.Second)
			if err != nil {
				t.Error(err)
			}
			if allowed {
				count.Add(1)
			}
		})
	}
	wg.Wait()
	if count.Load() != 10 {
		t.Fatalf("shared budget allowed %d attempts", count.Load())
	}
	ttl, err := first.PTTL(ctx, backends[0].key("attempt", key)).Result()
	if err != nil || ttl <= 0 || ttl > time.Second {
		t.Fatal("attempt counter has no bounded TTL", ttl, err)
	}
	if err := first.PExpire(ctx, backends[0].key("attempt", key), time.Millisecond).Err(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if allowed, err := backends[1].Allow(ctx, key, 10, time.Second); err != nil || !allowed {
		t.Fatal("expired shared budget did not reset", err)
	}
}
