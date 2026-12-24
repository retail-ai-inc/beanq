package auth

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type authRedisHook struct {
	mu       sync.Mutex
	values   map[string]string
	counters map[string]int64
	keys     []string
	fail     bool
}

func (h *authRedisHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) { return next(ctx, network, addr) }
}
func (h *authRedisHook) ProcessHook(redis.ProcessHook) redis.ProcessHook {
	return func(_ context.Context, cmd redis.Cmder) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.fail {
			err := errors.New("redis unavailable")
			cmd.SetErr(err)
			return err
		}
		args := cmd.Args()
		keyIndex := 1
		if cmd.Name() == "eval" {
			keyIndex = 3
		}
		key := args[keyIndex].(string)
		h.keys = append(h.keys, key)
		switch cmd.Name() {
		case "set":
			// SET NX PX must be used so a session always has a bounded lifetime.
			if len(args) < 6 || strings.ToLower(args[3].(string)) != "px" || args[4].(int64) <= 0 || strings.ToLower(args[5].(string)) != "nx" {
				return errors.New("missing session TTL or NX")
			}
			_, exists := h.values[key]
			cmd.(*redis.BoolCmd).SetVal(!exists)
			if !exists {
				h.values[key] = string(args[2].([]byte))
			}
		case "get":
			v, ok := h.values[key]
			if !ok {
				cmd.SetErr(redis.Nil)
				return redis.Nil
			}
			cmd.(*redis.StringCmd).SetVal(v)
		case "del":
			delete(h.values, key)
			cmd.(*redis.IntCmd).SetVal(1)
		case "eval":
			if args[2].(int) != 1 || !strings.Contains(args[1].(string), "PEXPIRE") {
				return errors.New("limiter is not atomic with expiry")
			}
			h.counters[key]++
			cmd.(*redis.Cmd).SetVal(h.counters[key])
		default:
			return errors.New("unexpected Redis command")
		}
		return nil
	}
}
func (h *authRedisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func TestRedisSessionRoundTripSharedRevocationAndLimiter(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "unused:6379"})
	t.Cleanup(func() { _ = client.Close() })
	hook := &authRedisHook{values: map[string]string{}, counters: map[string]int64{}}
	client.AddHook(hook)
	ctx := context.Background()
	first := NewManager(managerConfig(), NewRedisBackend(client, "beanq"))
	second := NewManager(managerConfig(), NewRedisBackend(client, "beanq"))
	token, _, err := first.Issue(ctx, first.RootSubject(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.Authenticate(ctx, token); err != nil {
		t.Fatal(err)
	}
	if err := second.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Authenticate(ctx, token); !errors.Is(err, ErrSession) {
		t.Fatal("session remained valid", err)
	}
	for i := range 3 {
		allowed, err := first.Backend.Allow(ctx, "account:private@example.com", 2, time.Minute)
		if err != nil || allowed != (i < 2) {
			t.Fatalf("attempt=%d allowed=%v err=%v", i, allowed, err)
		}
	}
	for _, key := range hook.keys {
		if strings.Contains(key, "private@example.com") || strings.Contains(key, token) || !strings.HasPrefix(key, "beanq:ui:auth:") {
			t.Fatal("unscoped or sensitive Redis key")
		}
	}
	hook.fail = true
	if _, err := second.Authenticate(ctx, token); !errors.Is(err, ErrSessionStorage) {
		t.Fatal("Redis error did not fail closed", err)
	}
}

func TestRedisSessionRejectsNonpositiveTTLBeforeWriting(t *testing.T) {
	backend := NewRedisBackend(nil, "test")
	for _, ttl := range []time.Duration{0, -time.Second} {
		if err := backend.Put(context.Background(), Session{}, ttl); !errors.Is(err, ErrSession) {
			t.Fatalf("ttl=%v err=%v", ttl, err)
		}
	}
}
