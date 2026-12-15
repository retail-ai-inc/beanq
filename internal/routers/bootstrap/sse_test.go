package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
)

type streamRecorder struct {
	*httptest.ResponseRecorder
	cancel    context.CancelFunc
	stopAfter int
	writes    int
	writeErr  error
	flushErr  error
	deadlines []time.Time
}

func (w *streamRecorder) Write(p []byte) (int, error) {
	w.writes++
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	n, err := w.ResponseRecorder.Write(p)
	if w.cancel != nil && w.writes == w.stopAfter {
		w.cancel()
	}
	return n, err
}

func (w *streamRecorder) FlushError() error {
	if w.flushErr != nil {
		return w.flushErr
	}
	w.ResponseRecorder.Flush()
	return nil
}

func (w *streamRecorder) SetWriteDeadline(deadline time.Time) error {
	w.deadlines = append(w.deadlines, deadline)
	return nil
}

func streamResults(t *testing.T, body string) []response.Result {
	t.Helper()
	var results []response.Result
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "data:") {
			var result response.Result
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data:")), &result); err != nil {
				t.Fatal(err)
			}
			results = append(results, result)
		}
	}
	return results
}

func TestStreamPollFailureClearsDataAndRecovers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/stream", nil)
	w := &streamRecorder{ResponseRecorder: httptest.NewRecorder(), cancel: cancel, stopAfter: 3}
	calls := 0
	err := sse.Data(w, r, "event_log", sse.Options{Interval: time.Millisecond, ContinueOnError: true}, func(context.Context) (any, error) {
		calls++
		if calls == 2 {
			return "stale", errors.New("secret database address")
		}
		return calls, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	results := streamResults(t, w.Body.String())
	if len(results) != 3 || results[0].Code != berror.SuccessCode || results[1].Data != nil || results[1].Code != berror.InternalServerErrorCode || results[2].Code != berror.SuccessCode || results[2].Data != float64(3) {
		t.Fatal(results)
	}
	if strings.Contains(w.Body.String(), "secret") {
		t.Fatal("internal details leaked")
	}
	if len(w.deadlines) != 6 || !w.deadlines[5].IsZero() {
		t.Fatal(w.deadlines)
	}
}

func TestStreamStopsOnWriteAndFlushFailure(t *testing.T) {
	for _, flush := range []bool{false, true} {
		failure := errors.New("disconnected")
		w := &streamRecorder{ResponseRecorder: httptest.NewRecorder()}
		if flush {
			w.flushErr = failure
		} else {
			w.writeErr = failure
		}
		calls := 0
		err := sse.Data(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil), "test", sse.Options{Interval: time.Hour}, func(context.Context) (any, error) { calls++; return "data", nil })
		if !errors.Is(err, failure) || calls != 1 {
			t.Fatalf("err=%v calls=%d", err, calls)
		}
	}
}

func TestStreamInitialDelayCanBeCanceledWithoutFetch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := sse.Data(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil), "test", sse.Options{InitialDelay: time.Hour, Interval: time.Hour}, func(context.Context) (any, error) { called = true; return nil, nil })
	if err != nil || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestStreamTerminalErrorIsFlushedOnce(t *testing.T) {
	w := httptest.NewRecorder()
	failure := errors.New("storage offline")
	err := sse.Data(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil), "test", sse.Options{Interval: time.Hour}, func(context.Context) (any, error) { return nil, failure })
	if !errors.Is(err, failure) || !w.Flushed || len(streamResults(t, w.Body.String())) != 1 {
		t.Fatalf("err=%v body=%s", err, w.Body.String())
	}
}

func TestStreamCanceledDuringFetchDoesNotWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := httptest.NewRecorder()
	_ = sse.Data(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil), "test", sse.Options{Interval: time.Hour}, func(context.Context) (any, error) { cancel(); return "late", nil })
	if w.Body.Len() != 0 {
		t.Fatal(w.Body.String())
	}
}
