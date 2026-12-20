//go:build integration

package resp2

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	beanq "github.com/retail-ai-inc/beanq/v4"
	"github.com/retail-ai-inc/beanq/v4/internal/driver/bredis"
)

func TestRemoteConsumerRedisIntegration(t *testing.T) {
	addr := os.Getenv("BEANQ_REMOTE_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("set BEANQ_REMOTE_TEST_REDIS_ADDR to test real Redis consumers")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	backend := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("BEANQ_REMOTE_TEST_REDIS_PASSWORD")})
	prefix := fmt.Sprintf("beanq_remote_it_%d", time.Now().UnixNano())
	t.Cleanup(func() {
		var cursor uint64
		for {
			keys, next, err := backend.Scan(context.Background(), cursor, prefix+"*", 100).Result()
			if err != nil {
				t.Error(err)
				break
			}
			if len(keys) > 0 {
				backend.Del(context.Background(), keys...)
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		_ = backend.Close()
	})
	broker := bredis.NewBrokerWithOptions(backend, bredis.BrokerOptions{Prefix: prefix, MaxLen: 100, NormalQueuePartitions: 1, SequenceQueuePartitions: 1, ConsumerWorkers: 2, ConsumerReaders: 1, DeadLetterIdle: 500 * time.Millisecond, GracefulShutdownTimeout: time.Second})
	client := beanq.New(&beanq.BeanqConfig{}, beanq.WithBroker(broker))
	publisher, _ := NewBeanqPublisher(client)
	consumer, _ := NewBeanqConsumer(client)
	c, _ := startTestServer(t, publisher, func(c *Config) {
		c.RequestTimeout = 2 * time.Second
		c.DeliveryLease = 500 * time.Millisecond
		c.Users[0].Consumer = consumer
		c.Users[0].Subscriptions = []Subscription{{Normal, Route{"c", "t"}}, {Delay, Route{"c", "t"}}, {Sequence, Route{"c", "t"}}}
	})
	rdb := redis.NewClient(&redis.Options{Addr: c.RemoteAddr().String(), Password: "secret", Protocol: 2, MaxRetries: -1, DisableIdentity: true})
	defer rdb.Close()
	fetch := func(mode string) []string {
		t.Helper()
		v, err := rdb.Do(ctx, "BQ.FETCH", mode, "c", "t").StringSlice()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ack := func(token string) {
		t.Helper()
		if err := rdb.Do(ctx, "BQ.ACK", token).Err(); err != nil {
			t.Fatal(err)
		}
	}
	status := func(id, order string) {
		t.Helper()
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			var state map[string]string
			var err error
			if order == "" {
				state, err = broker.WaitingAck(ctx, "c", "t", id)
			} else {
				state, err = broker.WaitingSequenceAck(ctx, "c", "t", order, id)
			}
			if err == nil && state["status"] == "success" {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("message %s status=%v err=%v", id, state, err)
			case <-ticker.C:
			}
		}
	}

	// Real normal engine retries the remote NACK and renews PEL idle time while
	// TOUCH keeps the remote client alive for longer than DeadLetterIdle.
	if err := client.BQ().WithContext(ctx).SetTimeToRun(10*time.Second).Retry(1).SetId("normal").Publish("c", "t", []byte("payload")); err != nil {
		t.Fatal(err)
	}
	first := fetch("normal")
	if err := rdb.Do(ctx, "BQ.NACK", first[0]).Err(); err != nil {
		t.Fatal(err)
	}
	second := fetch("normal")
	if first[0] == second[0] || second[1] != "normal" {
		t.Fatalf("retry=%q", second)
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	until := time.NewTimer(1100 * time.Millisecond)
loop:
	for {
		select {
		case <-ticker.C:
			if err := rdb.Do(ctx, "BQ.TOUCH", second[0]).Err(); err != nil {
				t.Fatal(err)
			}
		case <-until.C:
			break loop
		}
	}
	ticker.Stop()
	until.Stop()
	ack(second[0])
	status("normal", "")
	if err := rdb.Do(ctx, "BQ.ACK", first[0]).Err(); err == nil {
		t.Fatal("old attempt ACK accepted")
	}

	if err := client.BQ().WithContext(ctx).SetTimeToRun(10*time.Second).SetId("delay").PublishAtTime("c", "t", []byte("delayed"), time.Now().Add(100*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	delayed := fetch("delay")
	if delayed[1] != "delay" {
		t.Fatal(delayed)
	}
	ack(delayed[0])
	status("delay", "")

	for _, id := range []string{"seq-1", "seq-2"} {
		if err := client.BQ().WithContext(ctx).SetTimeToRun(10*time.Second).SetId(id).PublishSequence("c", "t", "order", []byte(id)).Error(); err != nil {
			t.Fatal(err)
		}
	}
	s1 := fetch("sequence")
	if s1[1] != "seq-1" {
		t.Fatal(s1)
	}
	if err := rdb.Do(ctx, "BQ.FETCH", "sequence", "c", "t", "BLOCK", 50).Err(); !errors.Is(err, redis.Nil) {
		t.Fatalf("successor delivered before ACK: %v", err)
	}
	ack(s1[0])
	s2 := fetch("sequence")
	if s2[1] != "seq-2" {
		t.Fatal(s2)
	}
	ack(s2[0])
	status("seq-2", "order")
}
