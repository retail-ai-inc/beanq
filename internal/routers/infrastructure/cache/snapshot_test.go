package cache

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSnapshotCacheCoalescesConcurrentRequestsAndIsolatesKeys(t *testing.T) {
	var cache Snapshot[int]
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	fetch := func(context.Context) (int, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		return 42, nil
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			value, err := cache.Load(context.Background(), "node", time.Minute, fetch)
			if err != nil || value != 42 {
				t.Errorf("value=%d err=%v", value, err)
			}
		})
	}
	<-entered
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
	value, err := cache.Load(context.Background(), "other", time.Minute, func(context.Context) (int, error) { calls.Add(1); return 7, nil })
	if err != nil || value != 7 || calls.Load() != 2 {
		t.Fatalf("value=%d err=%v calls=%d", value, err, calls.Load())
	}
}

func TestSnapshotCacheCanceledWaiterDoesNotCancelSharedFetch(t *testing.T) {
	var cache Snapshot[int]
	ctx, cancel := context.WithCancel(context.Background())
	entered := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		_, err := cache.Load(ctx, "node", time.Minute, func(sampleCtx context.Context) (int, error) {
			close(entered)
			<-release
			if err := sampleCtx.Err(); err != nil {
				return 0, err
			}
			return 42, nil
		})
		finished <- err
	}()
	<-entered
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(release)
	value, err := cache.Load(context.Background(), "node", time.Minute, func(context.Context) (int, error) { t.Error("shared fetch was discarded"); return 0, nil })
	if err != nil || value != 42 {
		t.Fatalf("value=%d err=%v", value, err)
	}
}

func TestSnapshotCacheRetriesFailuresAndExpiredValues(t *testing.T) {
	var cache Snapshot[int]
	failure := errors.New("redis unavailable")
	if _, err := cache.Load(context.Background(), "key", time.Minute, func(context.Context) (int, error) { return 0, failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	value, err := cache.Load(context.Background(), "key", time.Minute, func(context.Context) (int, error) { return 1, nil })
	if err != nil || value != 1 {
		t.Fatal(value, err)
	}
	cache.mu.Lock()
	cache.entries["key"].expires = time.Now().Add(-time.Second)
	cache.mu.Unlock()
	value, err = cache.Load(context.Background(), "key", time.Minute, func(context.Context) (int, error) { return 2, nil })
	if err != nil || value != 2 {
		t.Fatal(value, err)
	}
}

func TestSnapshotCacheBoundsRetainedEntries(t *testing.T) {
	var cache Snapshot[int]
	for i := range maxSnapshotEntries + 10 {
		_, err := cache.Load(context.Background(), fmt.Sprint(i), time.Minute, func(context.Context) (int, error) { return 1, nil })
		if err != nil {
			t.Fatal(err)
		}
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if len(cache.entries) != maxSnapshotEntries {
		t.Fatal(len(cache.entries))
	}
}

func TestSnapshotSamplerPanicReturnsFailureAndCanRetry(t *testing.T) {
	var cache Snapshot[int]
	_, err := cache.Load(context.Background(), "key", time.Minute, func(context.Context) (int, error) { panic("unexpected backend state") })
	if err == nil {
		t.Fatal("expected sampling failure")
	}
	value, err := cache.Load(context.Background(), "key", time.Minute, func(context.Context) (int, error) { return 7, nil })
	if err != nil || value != 7 {
		t.Fatal(value, err)
	}
}
