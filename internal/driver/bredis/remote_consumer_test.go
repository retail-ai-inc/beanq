package bredis

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	public "github.com/retail-ai-inc/beanq/v4/internal"
)

type remoteTestCallback struct {
	public.CallbackWithRetry
	ctx context.Context
}

func (c remoteTestCallback) ConsumerContext() context.Context { return c.ctx }

type leaseHook struct {
	mu                           sync.Mutex
	acquisitions, renewals, acks int
	owner                        string
	lost                         bool
	renewed                      chan struct{}
	once                         sync.Once
}

func (h *leaseHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("unexpected Redis dial")
	}
}
func (h *leaseHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (h *leaseHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		args := cmd.Args()
		if args[0] != "evalsha" {
			return errors.New("unexpected Redis command")
		}
		value := int64(1)
		switch args[1] {
		case acquireRemoteStream.Hash():
			h.acquisitions++
			h.owner = args[7].(string)
		case renewRemoteStream.Hash():
			h.renewals++
			h.once.Do(func() { close(h.renewed) })
			if h.lost {
				value = 0
			}
		case ackRemoteStream.Hash():
			h.acks++
			if h.lost {
				value = 0
			}
		case cleanupRemoteConsumer.Hash():
		default:
			return errors.New("unexpected Lua script")
		}
		cmd.(*redis.Cmd).SetVal(value)
		return nil
	}
}

func TestRemoteProcessingContextCancellationIsOptIn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	h := remoteTestCallback{ctx: ctx}
	child, stop := remoteProcessingContext(context.Background(), h)
	defer stop()
	cancel()
	select {
	case <-child.Done():
	case <-time.After(time.Second):
		t.Fatal("remote processing was not canceled")
	}
	parent := context.Background()
	local, stop := remoteProcessingContext(parent, public.NewCallbackWithRetry(nil, nil))
	defer stop()
	if local != parent {
		t.Fatal("local consumer context changed")
	}
}

func TestRemoteCancellationNeverProducesAcknowledgableResult(t *testing.T) {
	runCtx, cancel := context.WithCancel(context.Background())
	h := remoteTestCallback{ctx: runCtx, CallbackWithRetry: public.NewCallbackWithRetry(func(context.Context, map[string]any, ...int) (int, error) { cancel(); return 0, nil }, func(context.Context, error) { t.Error("unexpected failure callback") })}
	// Simulate cancellation before the worker's AfterFunc has propagated it.
	_, ok := executeMessage(context.Background(), public.Stream{Data: map[string]any{"timeToRun": time.Second}}, h, nil)
	if ok {
		t.Fatal("remote shutdown produced an acknowledgable result")
	}
}

func TestRemoteStreamRenewsAndFencesCompletion(t *testing.T) {
	hook := &leaseHook{renewed: make(chan struct{})}
	client := redis.NewClient(&redis.Options{Addr: "unused", MaxRetries: -1})
	defer client.Close()
	client.AddHook(hook)
	a := &streamQueueAdapter{client: client, base: &queueBase{deadLetterIdle: 6 * time.Millisecond}}
	h := remoteTestCallback{ctx: context.Background()}
	item := streamQueueDispatch{stream: "stream", message: redis.XMessage{ID: "1-0"}}
	ctx, owner, stop := a.remoteLease(context.Background(), h, "group", "reader", item)
	defer stop()
	if owner == "reader" {
		t.Fatal("execution did not get a unique owner")
	}
	select {
	case <-hook.renewed:
	case <-time.After(time.Second):
		t.Fatal("no heartbeat")
	}
	if err := a.acknowledge(ctx, h, "group", owner, item); err != nil {
		t.Fatal(err)
	}
	hook.mu.Lock()
	hook.lost = true
	hook.mu.Unlock()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("ownership loss did not cancel processing")
	}
	if err := a.acknowledge(context.Background(), h, "group", owner, item); !errors.Is(err, errRemoteOwnership) {
		t.Fatalf("stale completion=%v", err)
	}
}
