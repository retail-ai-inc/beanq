// Package logger provides BeanQ logging through the standard library log/slog.
// The default logger writes JSON to stdout at INFO level with service=beanq.
//
// # Usage
//
// Import log/slog and github.com/retail-ai-inc/beanq/v4/helper/logger.
// Configure the default before starting workers:
//
//	runtime, err := logger.New(logger.Config{
//		Level:   slog.LevelInfo,
//		Format:  logger.FormatJSON,
//		Service: "orders",
//		Env:     "production",
//	})
//	if err != nil {
//		return err
//	}
//	defer runtime.Close()
//	logger.SetDefault(runtime.Logger)
//
//	log := runtime.Logger.With(slog.String("component", "consumer"))
//	log.ErrorContext(ctx, "message processing failed",
//		slog.String("message_id", messageID),
//		slog.Any("error", err),
//	)
//	runtime.SetLevel(slog.LevelDebug)
//
// Set Level to slog.LevelWarn to suppress INFO and DEBUG in production while
// retaining WARN and ERROR. SetLevel changes the threshold at runtime for the
// runtime and all its child loggers.
//
// Constructors create independent instances. Prefer passing *slog.Logger to
// components with their own configuration. SetDefault affects BeanQ logging
// only; applications can call slog.SetDefault to replace the process logger.
// Replacing the default does not close the previous runtime or change existing
// child loggers.
//
// # Output and fields
//
// FormatJSON and FormatText use the official handlers. Fields follow slog
// conventions: time (RFC3339Nano), level, msg, optional source, and application
// attributes such as service, version, env, component, topic, channel,
// message_id, and error. Use stable messages and structured attributes instead
// of concatenating values. With returns an independent child logger. Context
// methods pass context to handlers but do not automatically extract trace IDs;
// bind them explicitly when available. Enable AddSource to include the logging
// call site. Record stacktrace explicitly at panic recovery boundaries when
// needed.
//
// # File rotation and shutdown
//
// To rotate files, configure:
//
//	File: &logger.FileConfig{
//		Filename:   "beanq.log",
//		MaxSize:    100,
//		MaxBackups: 3,
//		MaxAge:     7,
//		Compress:   true,
//	}
//
// Limits follow lumberjack conventions: size in MB, age in days, and zero
// values use its defaults. File and Output are mutually exclusive. Close the
// runtime after workers stop. Close is idempotent and releases internally
// owned files; caller-supplied writers remain owned by the caller. Standard
// handlers write synchronously and have no Sync method. File opening is lazy,
// and write failures follow standard slog behavior: logging methods do not
// return handler errors.
//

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
