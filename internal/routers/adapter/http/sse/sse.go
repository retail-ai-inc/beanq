package sse

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
)

type Options struct {
	InitialDelay    time.Duration
	Interval        time.Duration
	ContinueOnError bool
}

var ErrSkipEvent = errors.New("no stream update")

func Prepare(w http.ResponseWriter) error {
	if _, ok := w.(http.Flusher); !ok {
		return errors.New("streaming unsupported")
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	return nil
}

// runStream owns polling and flushing. It never starts a writer goroutine.
func RunStream(w http.ResponseWriter, r *http.Request, initial, interval time.Duration, emit func() error) error {
	if initial < 0 || interval <= 0 {
		return errors.New("invalid stream interval")
	}
	if err := Prepare(w); err != nil {
		return err
	}
	timer := time.NewTimer(initial)
	defer timer.Stop()
	controller := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-timer.C:
		}
		if r.Context().Err() != nil {
			return nil
		}
		// Limit each write, while leaving idle connections free of a global deadline.
		if err := controller.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		err := emit()
		if err == nil {
			err = controller.Flush()
		}
		if clearErr := controller.SetWriteDeadline(time.Time{}); err == nil && clearErr != nil && !errors.Is(clearErr, http.ErrNotSupported) {
			err = clearErr
		}
		if err != nil {
			return err
		}
		timer.Reset(interval)
	}
}

func Data(w http.ResponseWriter, r *http.Request, event string, options Options, fetch func(context.Context) (any, error)) error {
	return RunStream(w, r, options.InitialDelay, options.Interval, func() error {
		data, fetchErr := fetch(r.Context())
		if r.Context().Err() != nil {
			return r.Context().Err()
		}
		if errors.Is(fetchErr, ErrSkipEvent) {
			return nil
		}
		// A fresh result prevents a failed poll from retaining the last successful data.
		result := response.Result{Code: berror.SuccessCode, Msg: "", Data: data}
		if fetchErr != nil {
			logger.Default().ErrorContext(r.Context(), "SSE data fetch failed", "event", event, "error", fetchErr)
			result = response.Result{Code: berror.InternalServerErrorCode, Msg: "unable to load stream data"}
		}
		if err := result.EventMsg(w, event); err != nil {
			return err
		}
		if fetchErr != nil && !options.ContinueOnError {
			if err := http.NewResponseController(w).Flush(); err != nil {
				return err
			}
			return fetchErr
		}
		return nil
	})
}

func Name(r *http.Request) string {
	name, _ := r.Context().Value(EventName{}).(string)
	return name
}
