package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Runtime owns a logger's dynamic level and any internally opened output.
// It must not be copied. Stop logging before calling Close.
type Runtime struct {
	Logger    *slog.Logger
	level     slog.LevelVar
	closer    io.Closer
	closeOnce sync.Once
	closeErr  error
}

var defaultLogger atomic.Pointer[slog.Logger]

func init() {
	runtime, err := New(Config{})
	if err != nil {
		panic(err)
	}
	defaultLogger.Store(runtime.Logger)
}

// Default returns BeanQ's concurrency-safe default logger.
func Default() *slog.Logger { return defaultLogger.Load() }

// SetDefault replaces BeanQ's default without changing slog.Default or closing
// the previous output. Passing nil panics.
func SetDefault(log *slog.Logger) {
	if log == nil {
		panic("logger: nil default logger")
	}
	defaultLogger.Store(log)
}

// New creates an independent logger. It never changes either default logger.
func New(cfg Config) (*Runtime, error) {
	if cfg.Format == "" {
		cfg.Format = FormatJSON
	}
	if cfg.Format != FormatJSON && cfg.Format != FormatText {
		return nil, fmt.Errorf("logger: unsupported format %q", cfg.Format)
	}
	if cfg.Output != nil && cfg.File != nil {
		return nil, fmt.Errorf("logger: output and file are mutually exclusive")
	}
	if cfg.File != nil {
		if cfg.File.Filename == "" {
			return nil, fmt.Errorf("logger: file name is required")
		}
		if cfg.File.MaxSize < 0 || cfg.File.MaxAge < 0 || cfg.File.MaxBackups < 0 {
			return nil, fmt.Errorf("logger: file rotation limits must be non-negative")
		}
	}
	runtime := &Runtime{}
	runtime.level.Set(cfg.Level)
	output := cfg.Output
	if cfg.File != nil {
		file := &lumberjack.Logger{
			Filename:   cfg.File.Filename,
			MaxSize:    cfg.File.MaxSize,
			MaxAge:     cfg.File.MaxAge,
			MaxBackups: cfg.File.MaxBackups,
			LocalTime:  cfg.File.LocalTime,
			Compress:   cfg.File.Compress,
		}
		output = file
		runtime.closer = file
	}
	if output == nil {
		output = os.Stdout
	}
	options := &slog.HandlerOptions{Level: &runtime.level, AddSource: cfg.AddSource}
	var handler slog.Handler
	if cfg.Format == FormatText {
		handler = slog.NewTextHandler(output, options)
	} else {
		handler = slog.NewJSONHandler(output, options)
	}
	service := cfg.Service
	if service == "" {
		service = "beanq"
	}
	runtime.Logger = slog.New(handler).With(slog.String("service", service))
	if cfg.Version != "" {
		runtime.Logger = runtime.Logger.With(slog.String("version", cfg.Version))
	}
	if cfg.Env != "" {
		runtime.Logger = runtime.Logger.With(slog.String("env", cfg.Env))
	}
	return runtime, nil
}

// SetLevel changes the threshold for this runtime and all its child loggers.
func (r *Runtime) SetLevel(level slog.Level) { r.level.Set(level) }

// Close releases internally owned output once. Caller-supplied writers remain open.
func (r *Runtime) Close() error {
	r.closeOnce.Do(func() {
		if r.closer != nil {
			r.closeErr = r.closer.Close()
		}
	})
	return r.closeErr
}
