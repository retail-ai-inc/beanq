# Logging

BeanQ uses the standard library `log/slog`. The default logger writes JSON to stdout at INFO level with `service=beanq`.

```go
runtime, err := logger.New(logger.Config{
    Level: slog.LevelInfo,
    Format: logger.FormatJSON,
    Service: "orders",
    Env: "production",
})
if err != nil {
    return err
}
defer runtime.Close()
logger.SetDefault(runtime.Logger)

log := runtime.Logger.With(slog.String("component", "consumer"))
log.ErrorContext(ctx, "message processing failed",
    slog.String("message_id", messageID),
    slog.Any("error", err),
)
runtime.SetLevel(slog.LevelDebug)
```

Import `log/slog` and `github.com/retail-ai-inc/beanq/v4/helper/logger`. Constructors create independent instances. Prefer passing `*slog.Logger` to components with their own configuration. `logger.SetDefault` affects BeanQ logging only; applications can explicitly call `slog.SetDefault` to replace the process logger as well. Configure defaults before starting workers. Replacing the default does not close the previous runtime or change existing child loggers.

`FormatJSON` and `FormatText` use the official handlers. Fields follow slog conventions: `time` (RFC3339Nano), `level`, `msg`, optional `source`, and application attributes such as `service`, `version`, `env`, `component`, `topic`, `channel`, `message_id`, and `error`. Use stable messages and structured attributes instead of concatenating values. `With` returns an independent child logger. Context methods pass context to handlers but do not automatically extract trace IDs; bind them explicitly when available. Enable `AddSource` to include the logging call site. Record `stacktrace` explicitly at panic recovery boundaries when needed.

To rotate files, configure `File: &logger.FileConfig{Filename: "beanq.log", MaxSize: 100, MaxBackups: 3, MaxAge: 7, Compress: true}`. Limits follow lumberjack conventions: size in MB, age in days, and zero values use its defaults. File and Output are mutually exclusive. Close the runtime after workers stop. `Close` is idempotent and releases internally owned files; caller-supplied writers remain owned by the caller. Standard handlers write synchronously and have no `Sync` method. File opening is lazy, and write failures follow standard slog behavior: logging methods do not return handler errors.

## Migration from zap

The exported `ZapLogger`, `ZapLoggerConfig`, legacy `Logger` interface, `NewWithConfig`, and parameterless `New` API have been removed. Replace logging-site `logger.New()` calls with `logger.Default()`. Initialization uses `logger.New(logger.Config{})`, returning a runtime and an error. Map `EncoderType=console` to `FormatText`, `Pre` to `Service`, and rotation options to `FileConfig`. Text output and common fields differ from zap; update collectors that depend on `pre` or automatic error stack traces.

Use slog levels instead of numeric zap levels. Replace `Infof` with stable messages and attributes, `Infoj` with attributes or groups, and `Error(err)` with `Error("operation failed", "error", err)`. Replace `Panic` and `Fatal` with explicit logging followed by caller-controlled panic or exit. Library logger methods never terminate the process. Shutdown errors remain grouped, with a representative error in `error` and occurrence count in `count`.
