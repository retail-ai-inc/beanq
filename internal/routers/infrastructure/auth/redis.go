package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisBackend struct {
	client redis.UniversalClient
	prefix string
}

func NewRedisBackend(client redis.UniversalClient, prefix string) *RedisBackend {
	return &RedisBackend{client: client, prefix: prefix + ":ui:auth:"}
}
func (b *RedisBackend) key(kind, value string) string {
	digest := sha256.Sum256([]byte(value))
	return b.prefix + kind + ":" + hex.EncodeToString(digest[:])
}
func (b *RedisBackend) Put(ctx context.Context, s Session, ttl time.Duration) error {
	if ttl <= 0 {
		return ErrSession
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	ok, err := b.client.SetNX(ctx, b.key("session", s.ID), data, ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrSessionStorage
	}
	return nil
}
func (b *RedisBackend) Get(ctx context.Context, id string) (Session, error) {
	var s Session
	data, err := b.client.Get(ctx, b.key("session", id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return s, ErrSession
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}
func (b *RedisBackend) Delete(ctx context.Context, id string) error {
	return b.client.Del(ctx, b.key("session", id)).Err()
}
func (b *RedisBackend) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	// One key per script also works with Redis Cluster.
	const script = `local n = redis.call('INCR', KEYS[1]); if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end; return n`
	count, err := b.client.Eval(ctx, script, []string{b.key("attempt", key)}, window.Milliseconds()).Int64()
	return count <= int64(limit), err
}
