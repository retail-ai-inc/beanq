package routers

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
	ctx, stop := watchSSEAuthorization(context.Background(), time.Now().Add(30*time.Millisecond), time.Hour, func(context.Context) error { return nil })
	defer stop()
	awaitSSECancellation(t, ctx)
	if !errors.Is(context.Cause(ctx), errSSEAuthorization) {
		t.Fatal(context.Cause(ctx))
	}
}

func TestSSEAuthorizationRevocationStopsWatcher(t *testing.T) {
	var checks atomic.Int32
	ctx, stop := watchSSEAuthorization(context.Background(), time.Now().Add(time.Hour), time.Millisecond, func(context.Context) error {
		checks.Add(1)
		return errors.New("account disabled or role revoked")
	})
	awaitSSECancellation(t, ctx)
	stop()
	stop()
	if !errors.Is(context.Cause(ctx), errSSEAuthorization) || checks.Load() != 1 {
		t.Fatalf("cause=%v checks=%d", context.Cause(ctx), checks.Load())
	}
}

func TestSSEAuthorizationDisconnectCancelsLookup(t *testing.T) {
	parent, disconnect := context.WithCancel(context.Background())
	started := make(chan struct{})
	ctx, stop := watchSSEAuthorization(parent, time.Now().Add(time.Hour), time.Millisecond, func(checkCtx context.Context) error {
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
	writer := &sseAuthorizedWriter{ResponseWriter: recorder, ctx: ctx}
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
	expires := jwt.NewNumericDate(time.Now().Add(2 * time.Second))
	token, err := bjwt.MakeHsToken(bjwt.Claim{UserName: "root", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: expires}}, []byte(config.JwtKey))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req = req.WithContext(context.WithValue(req.Context(), policyKey{}, accessPolicy{mode: accessPermission, permission: PermissionEventRead}))
	recorder := httptest.NewRecorder()
	AuthSSE(nil, config, "event_log")(func(w http.ResponseWriter, r *http.Request) {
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
	req = req.WithContext(context.WithValue(req.Context(), policyKey{}, accessPolicy{mode: accessPermission, permission: PermissionEventRead}))
	recorder := httptest.NewRecorder()
	AuthSSE(nil, config, "event_log")(func(http.ResponseWriter, *http.Request) { t.Error("handler called without expiry") })(recorder, req)
	if !strings.Contains(recorder.Body.String(), "1004") {
		t.Fatal(recorder.Body.String())
	}
}
