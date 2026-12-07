package logger

import (
	"io"
	"log/slog"
)

const (
	FormatJSON = "json"
	FormatText = "text"
)

// Config selects output and common attributes. Its zero value writes JSON to
// stdout at INFO level with service=beanq. Output and File are mutually exclusive.
type Config struct {
	Level     slog.Level
	Format    string
	Output    io.Writer
	Service   string
	Version   string
	Env       string
	AddSource bool
	File      *FileConfig
}

// FileConfig uses lumberjack rotation limits: MaxSize in MB and MaxAge in days.
// Zero values use lumberjack defaults. The file is opened on the first write.
type FileConfig struct {
	Filename   string
	MaxSize    int
	MaxAge     int
	MaxBackups int
	LocalTime  bool
	Compress   bool
}
