package cache

import (
	"context"
	"errors"
	"runtime/debug"
	"sync"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/logger"
)

const maxSnapshotEntries = 32

type snapshotEntry[T any] struct {
	value   T
	err     error
	done    chan struct{}
	expires time.Time
	ready   bool
}

// Snapshot shares read-only snapshots within one handler and Redis client.
// Waiters cancel independently; successful samples expire and failures are not cached.
type Snapshot[T any] struct {
	mu      sync.Mutex
	entries map[string]*snapshotEntry[T]
}

func (c *Snapshot[T]) Load(ctx context.Context, key string, ttl time.Duration, fetch func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	c.mu.Lock()
	now := time.Now()
	if c.entries == nil {
		c.entries = make(map[string]*snapshotEntry[T])
	}
	entry := c.entries[key]
	if entry != nil && entry.ready && !now.Before(entry.expires) {
		delete(c.entries, key)
		entry = nil
	}
	if entry == nil {
		if len(c.entries) >= maxSnapshotEntries {
			var oldestKey string
			var oldest *snapshotEntry[T]
			for k, v := range c.entries {
				if v.ready && (oldest == nil || v.expires.Before(oldest.expires)) {
					oldestKey, oldest = k, v
				}
			}
			if oldest == nil {
				c.mu.Unlock()
				return zero, errors.New("snapshot sampling capacity exceeded")
			}
			delete(c.entries, oldestKey)
		}
		entry = &snapshotEntry[T]{done: make(chan struct{})}
		c.entries[key] = entry
		go func() {
			sampleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			value, err := func() (value T, err error) {
				defer func() {
					if recovered := recover(); recovered != nil {
						logger.Default().ErrorContext(sampleCtx, "snapshot sampler panicked", "stacktrace", string(debug.Stack()))
						err = errors.New("snapshot sampling failed")
					}
				}()
				return fetch(sampleCtx)
			}()
			c.mu.Lock()
			entry.value, entry.err, entry.ready = value, err, true
			entry.expires = time.Now().Add(ttl)
			if err != nil {
				delete(c.entries, key)
			}
			close(entry.done)
			c.mu.Unlock()
		}()
	}
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-entry.done:
		return entry.value, entry.err
	}
}
