package bredis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	public "github.com/retail-ai-inc/beanq/v4/internal"
	"github.com/rs/xid"
)

// This optional capability leaves existing local callbacks unchanged.
type remoteConsumer interface{ ConsumerContext() context.Context }

func remoteConsumerCanceled(handler public.CallbackWithRetry) bool {
	remote, ok := handler.(remoteConsumer)
	return ok && remote.ConsumerContext().Err() != nil
}

func remoteProcessingContext(ctx context.Context, handler public.CallbackWithRetry) (context.Context, context.CancelFunc) {
	remote, ok := handler.(remoteConsumer)
	if !ok {
		return ctx, func() {}
	}
	child, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(remote.ConsumerContext(), cancel)
	if remote.ConsumerContext().Err() != nil {
		cancel()
	}
	return child, func() { stop(); cancel() }
}

// Check owner and reset PEL idle time atomically. JUSTID avoids incrementing the
// delivery count. Never claim ownership from another consumer during renewal.
var renewRemoteStream = redis.NewScript(`
local p = redis.call('XPENDING', KEYS[1], ARGV[1], ARGV[3], ARGV[3], 1)
if #p == 0 or p[1][2] ~= ARGV[2] then return 0 end
local ids = redis.call('XCLAIM', KEYS[1], ARGV[1], ARGV[2], 0, ARGV[3], 'JUSTID')
return #ids
`)

// Give each execution its own PEL owner, fencing concurrent attempts even when
// XAUTOCLAIM runs again on the same partition reader.
var acquireRemoteStream = redis.NewScript(`
local p = redis.call('XPENDING', KEYS[1], ARGV[1], ARGV[3], ARGV[3], 1)
if #p == 0 or p[1][2] ~= ARGV[2] then return 0 end
local ids = redis.call('XCLAIM', KEYS[1], ARGV[1], ARGV[4], 0, ARGV[3], 'JUSTID')
return #ids
`)

var cleanupRemoteConsumer = redis.NewScript(`
local p = redis.call('XPENDING', KEYS[1], ARGV[1], '-', '+', 1, ARGV[2])
if #p == 0 then redis.call('XGROUP', 'DELCONSUMER', KEYS[1], ARGV[1], ARGV[2]) end
return 1
`)

var ackRemoteStream = redis.NewScript(`
local p = redis.call('XPENDING', KEYS[1], ARGV[1], ARGV[3], ARGV[3], 1)
if #p == 0 or p[1][2] ~= ARGV[2] then return 0 end
redis.call('XACK', KEYS[1], ARGV[1], ARGV[3])
redis.call('XDEL', KEYS[1], ARGV[3])
return 1
`)

var errRemoteOwnership = errors.New("remote stream delivery ownership lost")

func (a *streamQueueAdapter) remoteLease(ctx context.Context, handler public.CallbackWithRetry, group, consumer string, item streamQueueDispatch) (context.Context, string, func()) {
	if _, ok := handler.(remoteConsumer); !ok {
		return ctx, consumer, func() {}
	}
	owner := consumer + "-remote-" + xid.New().String()
	leaseCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	renew := func() bool {
		n, err := renewRemoteStream.Run(leaseCtx, a.client, []string{item.stream}, group, owner, item.message.ID).Int()
		return err == nil && n == 1
	}
	n, err := acquireRemoteStream.Run(leaseCtx, a.client, []string{item.stream}, group, consumer, item.message.ID, owner).Int()
	if err != nil || n != 1 {
		cancel()
		close(done)
	} else {
		go func() {
			defer close(done)
			interval := max(a.base.deadLetterIdle/3, time.Millisecond)
			timer := time.NewTicker(interval)
			defer timer.Stop()
			for {
				select {
				case <-leaseCtx.Done():
					return
				case <-timer.C:
					if !renew() {
						cancel()
						return
					}
				}
			}
		}()
	}
	return leaseCtx, owner, func() {
		cancel()
		<-done
		// Deleting a consumer with pending work would discard its PEL entries.
		// Cleanup is conditional and runs with a bounded independent context.
		cleanupCtx, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		_ = cleanupRemoteConsumer.Run(cleanupCtx, a.client, []string{item.stream}, group, owner).Err()
	}
}

func (a *streamQueueAdapter) acknowledge(ctx context.Context, handler public.CallbackWithRetry, group, consumer string, item streamQueueDispatch) error {
	if _, ok := handler.(remoteConsumer); !ok {
		return ackAndDelete(ctx, a.client, a.base.wait, item.stream, group, item.message.ID)
	}
	if !a.base.wait.enabled() {
		n, err := ackRemoteStream.Run(ctx, a.client, []string{item.stream}, group, consumer, item.message.ID).Int()
		if err != nil {
			return err
		}
		if n != 1 {
			return errRemoteOwnership
		}
		return nil
	}
	cmd, err := a.base.wait.execute(ctx, a.client, item.stream, func(pipe redis.Pipeliner) redis.Cmder {
		return ackRemoteStream.Eval(ctx, pipe, []string{item.stream}, group, consumer, item.message.ID)
	})
	if err == nil && cmd.(*redis.Cmd).Val() != int64(1) {
		return errRemoteOwnership
	}
	return err
}
