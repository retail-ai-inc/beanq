package routers

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var errSSEAuthorization = errors.New("SSE authorization ended")

// The watcher never writes to the response; the serving goroutine owns all writes.
func watchSSEAuthorization(parent context.Context, expires time.Time, interval time.Duration, check func(context.Context) error) (context.Context, func()) {
	deadlineCtx, cancelDeadline := context.WithDeadlineCause(parent, expires, errSSEAuthorization)
	ctx, cancel := context.WithCancelCause(deadlineCtx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				checkCtx, stop := context.WithTimeout(ctx, 5*time.Second)
				err := check(checkCtx)
				stop()
				if err != nil {
					cancel(errSSEAuthorization)
					return
				}
			}
		}
	}()
	return ctx, func() {
		cancel(context.Canceled)
		cancelDeadline()
		<-done
	}
}

// Block late writes when a handler races with expiration or revocation.
type sseAuthorizedWriter struct {
	http.ResponseWriter
	ctx context.Context
}

func (w *sseAuthorizedWriter) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.ResponseWriter.Write(p)
}
func (w *sseAuthorizedWriter) Flush() {
	if w.ctx.Err() == nil {
		w.ResponseWriter.(http.Flusher).Flush()
	}
}
func (w *sseAuthorizedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
