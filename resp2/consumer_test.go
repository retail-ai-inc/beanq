package resp2

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	beanq "github.com/retail-ai-inc/beanq/v4"
)

type consumeFunc func(context.Context, Subscription, beanq.IConsumeHandle) error

func (f consumeFunc) Consume(ctx context.Context, sub Subscription, h beanq.IConsumeHandle) error {
	return f(ctx, sub, h)
}

func fetchDelivery(t *testing.T, h *RemoteConsumeHandler) *delivery {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	d, err := h.fetch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRemoteHandlerACKNACKAndStaleTokens(t *testing.T) {
	h := newRemoteHandler(context.Background(), time.Second, 2)
	for _, action := range []string{"BQ.ACK", "BQ.NACK"} {
		result := make(chan error, 1)
		go func() { result <- h.Handle(context.Background(), &beanq.Message{Id: "same-id", Payload: "a\x00b"}) }()
		d := fetchDelivery(t, h)
		if !h.update(d.token, action) {
			t.Fatal("completion rejected")
		}
		if h.update(d.token, "BQ.ACK") {
			t.Fatal("stale token accepted")
		}
		select {
		case err := <-result:
			if (action == "BQ.ACK" && err != nil) || (action == "BQ.NACK" && !errors.Is(err, errRemoteFailed)) {
				t.Fatalf("%s: %v", action, err)
			}
		case <-time.After(time.Second):
			t.Fatal("callback did not finish")
		}
	}
}

func TestRemoteLeaseTouchExpiryAndDeadline(t *testing.T) {
	h := newRemoteHandler(context.Background(), 50*time.Millisecond, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- h.Handle(ctx, &beanq.Message{Id: "id"}) }()
	d := fetchDelivery(t, h)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if ctx.Err() == nil {
				_ = h.update(d.token, "BQ.TOUCH")
			}
		case err := <-result:
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("TOUCH did not preserve hard deadline: %v", err)
			}
			if h.update(d.token, "BQ.ACK") {
				t.Fatal("accepted expired callback")
			}
			return
		}
	}
}

func TestRemoteLeaseExpiresAndBackpressureCancels(t *testing.T) {
	h := newRemoteHandler(context.Background(), 20*time.Millisecond, 1)
	first := make(chan error, 1)
	go func() { first <- h.Handle(context.Background(), &beanq.Message{Id: "first"}) }()
	d := fetchDelivery(t, h)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := h.Handle(ctx, &beanq.Message{Id: "second"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case err := <-first:
		if !errors.Is(err, errDeliveryExpired) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("lease never expired")
	}
	if h.update(d.token, "BQ.TOUCH") {
		t.Fatal("revived expired lease")
	}
}

func TestConsumeCommandsOverRedisClient(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	results := make(chan error, 2)
	source := consumeFunc(func(ctx context.Context, sub Subscription, h beanq.IConsumeHandle) error {
		for i := 0; i < 2; i++ {
			mu.Lock()
			attempts++
			mu.Unlock()
			// The source represents the existing engine's retry callback contract.
			results <- h.Handle(ctx, &beanq.Message{Id: "same-id", Payload: "a\x00\r\nb", OrderKey: "order"})
		}
		<-ctx.Done()
		return ctx.Err()
	})
	c, _ := startTestServer(t, nil, func(c *Config) {
		c.Users[0].Consumer = source
		c.Users[0].Subscriptions = []Subscription{{Mode: Sequence, Route: Route{"c", "t"}}}
	})
	rdb := redis.NewClient(&redis.Options{Addr: c.RemoteAddr().String(), Password: "secret", Protocol: 2, MaxRetries: -1, DisableIdentity: true})
	defer rdb.Close()
	ctx := context.Background()
	first, err := rdb.Do(ctx, "BQ.FETCH", "sequence", "c", "t", "BLOCK", 1000).StringSlice()
	if err != nil || len(first) != 5 {
		t.Fatalf("fetch=%q err=%v", first, err)
	}
	if first[1] != "same-id" || first[2] != "a\x00\r\nb" || first[3] != "order" {
		t.Fatal(first)
	}
	if err := rdb.Do(ctx, "BQ.TOUCH", first[0]).Err(); err != nil {
		t.Fatal(err)
	}
	if err := rdb.Do(ctx, "BQ.NACK", first[0]).Err(); err != nil {
		t.Fatal(err)
	}
	if err := <-results; !errors.Is(err, errRemoteFailed) {
		t.Fatal(err)
	}
	second, err := rdb.Do(ctx, "BQ.FETCH", "sequence", "c", "t", "BLOCK", 1000).StringSlice()
	if err != nil {
		t.Fatal(err)
	}
	if first[0] == second[0] {
		t.Fatal("retry reused delivery token")
	}
	if err := rdb.Do(ctx, "BQ.ACK", first[0]).Err(); err == nil {
		t.Fatal("old ACK accepted")
	}
	if err := rdb.Do(ctx, "BQ.ACK", second[0]).Err(); err != nil {
		t.Fatal(err)
	}
	if err := <-results; err != nil {
		t.Fatal(err)
	}
	if err := rdb.Do(ctx, "BQ.FETCH", "normal", "c", "t").Err(); err == nil {
		t.Fatal("unauthorized mode accepted")
	}
	if err := rdb.Do(ctx, "BQ.FETCH", "sequence", "c", "t", "BLOCK", 1).Err(); !errors.Is(err, redis.Nil) {
		t.Fatalf("empty fetch=%v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if attempts != 2 {
		t.Fatal(attempts)
	}
}

func TestConsumerShutdownCancelsAndTokenIsolation(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan error, 1)
	c, s := startTestServer(t, nil, func(c *Config) {
		c.Users[0].Consumer = consumeFunc(func(ctx context.Context, _ Subscription, h beanq.IConsumeHandle) error {
			close(started)
			err := h.Handle(ctx, &beanq.Message{Id: "id"})
			finished <- err
			return err
		})
		c.Users[0].Subscriptions = []Subscription{{Mode: Normal, Route: Route{"c", "t"}}}
	})
	<-started
	rdb := redis.NewClient(&redis.Options{Addr: c.RemoteAddr().String(), Password: "secret", Protocol: 2, MaxRetries: -1, DisableIdentity: true})
	defer rdb.Close()
	fields, err := rdb.Do(context.Background(), "BQ.FETCH", "normal", "c", "t").StringSlice()
	if err != nil {
		t.Fatal(err)
	}
	other := newRemoteHandler(context.Background(), time.Second, 1)
	if other.update(fields[0], "BQ.ACK") {
		t.Fatal("cross-user token accepted")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
