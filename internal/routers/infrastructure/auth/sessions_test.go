package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/ui"
)

func managerConfig() ui.Ui {
	cfg := ui.Ui{JwtKey: strings.Repeat("k", 32), ExpiresAt: time.Hour, Issuer: "test", Subject: "UI"}
	cfg.Root.UserName, cfg.Root.Password = "root", "private-root-password"
	return cfg
}

func TestSessionSharedRevocationAndServerLifetime(t *testing.T) {
	ctx := context.Background()
	backend := NewMemoryBackend()
	first, second := NewManager(managerConfig(), backend), NewManager(managerConfig(), backend)
	token, expires, err := first.Issue(ctx, first.RootSubject(), 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(expires) > time.Hour {
		t.Fatal("client extended server lifetime")
	}
	if _, err := second.Authenticate(ctx, token); err != nil {
		t.Fatal("second instance rejected shared session", err)
	}
	if err := second.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Authenticate(ctx, token); !errors.Is(err, ErrSession) {
		t.Fatalf("revoked session accepted: %v", err)
	}
}

func TestRootSessionBoundToAuthenticationSourceAndCredentials(t *testing.T) {
	ctx := context.Background()
	backend := NewMemoryBackend()
	manager := NewManager(managerConfig(), backend)
	token, _, err := manager.Issue(ctx, manager.RootSubject(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cfg := manager.Config
	cfg.Root.Password = "replacement-root-password"
	if _, err := NewManager(cfg, backend).Authenticate(ctx, token); !errors.Is(err, ErrSession) {
		t.Fatal("root password change retained old session")
	}
	rootFromDatabase := Subject{UserName: "root", AccountID: "database-id", Version: "version", Source: SourceLocal}
	if _, _, err := manager.Issue(ctx, rootFromDatabase, time.Hour); !errors.Is(err, ErrSession) {
		t.Fatal("database identity inherited root")
	}
}

type failedBackend struct{ Backend }

func (failedBackend) Put(context.Context, Session, time.Duration) error {
	return errors.New("private backend error")
}
func (failedBackend) Get(context.Context, string) (Session, error) {
	return Session{}, errors.New("private backend error")
}
func (failedBackend) Delete(context.Context, string) error {
	return errors.New("private backend error")
}

func TestSessionStorageFailsClosed(t *testing.T) {
	ctx := context.Background()
	manager := NewManager(managerConfig(), NewMemoryBackend())
	token, _, err := manager.Issue(ctx, manager.RootSubject(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	manager.Backend = failedBackend{}
	if _, _, err := manager.Issue(ctx, manager.RootSubject(), time.Hour); !errors.Is(err, ErrSessionStorage) {
		t.Fatal(err)
	}
	if _, err := manager.Authenticate(ctx, token); !errors.Is(err, ErrSessionStorage) {
		t.Fatal(err)
	}
	if err := manager.Revoke(ctx, token); !errors.Is(err, ErrSessionStorage) {
		t.Fatal(err)
	}
}

func TestConcurrentAttemptBudget(t *testing.T) {
	backend := NewMemoryBackend()
	var allowed atomic.Int32
	var workers sync.WaitGroup
	for range 100 {
		workers.Go(func() {
			ok, err := backend.Allow(context.Background(), "account", 10, time.Minute)
			if err != nil {
				t.Error(err)
			}
			if ok {
				allowed.Add(1)
			}
		})
	}
	workers.Wait()
	if allowed.Load() != 10 {
		t.Fatalf("allowed %d attempts", allowed.Load())
	}
	backend.mu.Lock()
	backend.attempts["account"] = attempt{count: 10, expires: time.Now().Add(-time.Second)}
	backend.mu.Unlock()
	if ok, err := backend.Allow(context.Background(), "account", 10, time.Minute); err != nil || !ok {
		t.Fatal("expired budget did not reset")
	}
}
