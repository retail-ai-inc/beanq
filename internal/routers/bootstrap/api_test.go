package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
	pub "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/publisher"
)

type fakePublisher struct{ called bool }

func (f *fakePublisher) Publish(context.Context, map[string]any) error { f.called = true; return nil }

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(`{"known":1,"extra":2}`))
	w := httptest.NewRecorder()
	var input struct {
		Known int `json:"known"`
	}
	if err := request.DecodeJSON(w, req, &input); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestPublishRetryRejectsUnsupportedType(t *testing.T) {
	err := pub.Publish(context.Background(), map[string]any{"moodType": "sequential"}, func(string) pub.Queue { return nil })
	if err == nil {
		t.Fatal("expected sequential retry to fail")
	}
}

func TestPublishRetryUsesFactory(t *testing.T) {
	publisher := &fakePublisher{}
	err := pub.Publish(context.Background(), map[string]any{"moodType": "normal"}, func(string) pub.Queue { return publisher })
	if err != nil || !publisher.called {
		t.Fatalf("publisher not called: %v", err)
	}
}

func TestCompareStreamIDUsesNumericOrder(t *testing.T) {
	if redisstore.CompareStreamID("10-2", "9-100") <= 0 {
		t.Fatal("expected 10-2 after 9-100")
	}
	if redisstore.CompareStreamID("10-2", "10-11") >= 0 {
		t.Fatal("expected sequence 2 before 11")
	}
}

func TestStreamEventsEmitsImmediatelyAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/stream", nil).WithContext(ctx)
	res := httptest.NewRecorder()
	calls := 0
	err := sse.RunStream(res, req, 0, time.Millisecond, func() error {
		calls++
		if calls == 2 {
			cancel()
		}
		return nil
	})
	if err != nil {
		t.Fatalf("streamEvents returned error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("streamEvents emitted %d times, want 2", calls)
	}
	if got := res.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("Content-Type = %q", got)
	}
}
