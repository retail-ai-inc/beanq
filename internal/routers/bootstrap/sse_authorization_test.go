package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

func awaitSSECancellation(t *testing.T, ctx context.Context) {
	t.Helper()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("SSE context was not canceled")
	}
}

func TestSSEAuthorizationExpires(t *testing.T) {
	ctx, stop := middleware.WatchSSEAuthorization(context.Background(), time.Now().Add(30*time.Millisecond), time.Hour, func(context.Context) error { return nil })
	defer stop()
	awaitSSECancellation(t, ctx)
	if !errors.Is(context.Cause(ctx), middleware.ErrSSEAuthorization) {
		t.Fatal(context.Cause(ctx))
	}
}

func TestSSEAuthorizationRevocationStopsWatcher(t *testing.T) {
	var checks atomic.Int32
	ctx, stop := middleware.WatchSSEAuthorization(context.Background(), time.Now().Add(time.Hour), time.Millisecond, func(context.Context) error {
		checks.Add(1)
		return errors.New("account disabled or role revoked")
	})
	awaitSSECancellation(t, ctx)
	stop()
	stop()
	if !errors.Is(context.Cause(ctx), middleware.ErrSSEAuthorization) || checks.Load() != 1 {
		t.Fatalf("cause=%v checks=%d", context.Cause(ctx), checks.Load())
	}
}

func TestSSEAuthorizationDisconnectCancelsLookup(t *testing.T) {
	parent, disconnect := context.WithCancel(context.Background())
	started := make(chan struct{})
	ctx, stop := middleware.WatchSSEAuthorization(parent, time.Now().Add(time.Hour), time.Millisecond, func(checkCtx context.Context) error {
		close(started)
		<-checkCtx.Done()
		return checkCtx.Err()
	})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("lookup did not start")
	}
	disconnect()
	awaitSSECancellation(t, ctx)
	stop()
	if !errors.Is(context.Cause(ctx), context.Canceled) {
		t.Fatal(context.Cause(ctx))
	}
}

func TestSSEWriterBlocksDataAfterRevocation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	recorder := httptest.NewRecorder()
	writer := &middleware.SseAuthorizedWriter{ResponseWriter: recorder, Ctx: ctx}
	cancel()
	if n, err := writer.Write([]byte("secret")); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("n=%d err=%v", n, err)
	}
	writer.Flush()
	if recorder.Body.Len() != 0 || recorder.Flushed {
		t.Fatal("canceled stream wrote or flushed data")
	}
}

func TestAuthSSEEndsHandlerAndEmitsAuthError(t *testing.T) {
	config := ui.Ui{}
	config.Root.UserName = "root"
	config.JwtKey = "test-only-key"
	backend := tokens.NewMemoryBackend()
	manager := tokens.NewManager(config, backend)
	token, expiry, err := manager.Issue(context.Background(), manager.RootSubject(), 2*time.Second)
	expires := jwt.NewNumericDate(expiry)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/events", nil)
	req.AddCookie(&http.Cookie{Name: "custom_session", Value: token})
	req = req.WithContext(context.WithValue(req.Context(), middleware.PolicyKey{}, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: identity.PermissionEventRead}))
	recorder := httptest.NewRecorder()
	middleware.AuthSSE(nil, config, "event_log", "custom_session", backend)(func(w http.ResponseWriter, r *http.Request) {
		deadline, ok := r.Context().Deadline()
		if !ok || !deadline.Equal(expires.Time) {
			t.Error("missing JWT expiry deadline")
		}
		awaitSSECancellation(t, r.Context())
		if _, err := w.Write([]byte("late-secret")); err == nil {
			t.Error("late write accepted")
		}
	})(recorder, req)
	body := recorder.Body.String()
	if !strings.Contains(body, "1004") || strings.Contains(body, "late-secret") {
		t.Fatal(body)
	}
}

func TestAuthSSERejectsMissingExpiration(t *testing.T) {
	config := ui.Ui{}
	config.Root.UserName = "root"
	config.JwtKey = "test-only-key"
	token, err := bjwt.MakeHsToken(bjwt.Claim{UserName: "root"}, []byte(config.JwtKey))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req = req.WithContext(context.WithValue(req.Context(), middleware.PolicyKey{}, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: identity.PermissionEventRead}))
	recorder := httptest.NewRecorder()
	middleware.AuthSSE(nil, config, "event_log", middleware.AuthCookieName, tokens.NewMemoryBackend())(func(http.ResponseWriter, *http.Request) { t.Error("handler called without expiry") })(recorder, req)
	if !strings.Contains(recorder.Body.String(), "1004") {
		t.Fatal(recorder.Body.String())
	}
}
