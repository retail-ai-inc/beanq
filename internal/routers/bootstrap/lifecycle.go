package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/internal/boptions"
	"go.uber.org/fx"
)

func Run(ctx context.Context, timeout time.Duration, options ...fx.Option) error {
	if timeout <= 0 {
		timeout = boptions.DefaultGracefulShutdownTimeout
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if ctx.Err() != nil {
		return nil
	}
	done := make(chan error, 1)
	app := fx.New(fx.NopLogger, fx.Options(options...), fx.Invoke(func(lc fx.Lifecycle, server *http.Server) {
		var addr string
		lc.Append(fx.Hook{
			OnStart: func(ctx context.Context) error {
				ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
				if err != nil {
					return fmt.Errorf("serve UI: %w", err)
				}
				addr = ln.Addr().String()
				logger.Default().Info("UI started", "addr", addr)
				go func() {
					err := server.Serve(ln)
					if errors.Is(err, http.ErrServerClosed) {
						err = nil
					}
					done <- err
				}()
				return nil
			},
			OnStop: func(ctx context.Context) error {
				shutdown, cancel := context.WithTimeout(ctx, timeout)
				defer cancel()
				err := server.Shutdown(shutdown)
				forced := IsShutdownTimeout(err)
				if forced {
					err = server.Close()
				}
				if err == nil {
					logger.Default().Info("UI stopped", "addr", addr, "forced", forced)
				}
				return err
			},
		})
	}))
	// Allow Fx to finish startup and roll back hooks even if the caller cancels.
	start, cancelStart := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancelStart()
	if err := app.Start(start); err != nil {
		return err
	}
	var serveErr error
	select {
	case serveErr = <-done:
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 2*timeout)
	defer cancel()
	return errors.Join(serveErr, app.Stop(shutdown))
}

func IsShutdownTimeout(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}
