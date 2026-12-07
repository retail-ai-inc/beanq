package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestRuntime(t *testing.T, cfg Config) *Runtime {
	t.Helper()
	runtime, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := runtime.Close(); err != nil {
			t.Error(err)
		}
	})
	return runtime
}

func decodeRecords(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buffer.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	return records
}

func TestStructuredOutputAndLevel(t *testing.T) {
	var buffer bytes.Buffer
	runtime := newTestRuntime(t, Config{Output: &buffer, Service: "orders", Version: "1", Env: "test", AddSource: true})
	child := runtime.Logger.With("component", "consumer")
	child.Debug("hidden")
	child.ErrorContext(context.Background(), "processing failed", "error", errors.New("broken"), "message_id", "123")
	runtime.SetLevel(slog.LevelDebug)
	child.Debug("visible")
	records := decodeRecords(t, &buffer)
	if len(records) != 2 {
		t.Fatalf("records = %v", records)
	}
	record := records[0]
	for key, want := range map[string]any{"service": "orders", "version": "1", "env": "test", "component": "consumer", "level": "ERROR", "msg": "processing failed", "error": "broken", "message_id": "123"} {
		if record[key] != want {
			t.Errorf("%s = %v, want %v", key, record[key], want)
		}
	}
	if _, err := time.Parse(time.RFC3339Nano, record["time"].(string)); err != nil {
		t.Fatal(err)
	}
	source := record["source"].(map[string]any)
	if !strings.HasSuffix(source["file"].(string), "logger_test.go") {
		t.Fatalf("source = %v", source)
	}
	if records[1]["level"] != "DEBUG" {
		t.Fatalf("debug record = %v", records[1])
	}
}

func TestIndependentRuntimesAndText(t *testing.T) {
	var first, second bytes.Buffer
	firstRuntime := newTestRuntime(t, Config{Output: &first})
	secondRuntime := newTestRuntime(t, Config{Output: &second, Format: FormatText, Level: slog.LevelError})
	firstRuntime.Logger.Info("first")
	secondRuntime.Logger.Info("hidden")
	secondRuntime.Logger.Error("second")
	if !strings.Contains(first.String(), `"msg":"first"`) || strings.Contains(first.String(), "second") {
		t.Fatal(first.String())
	}
	if !strings.Contains(second.String(), "msg=second") || strings.Contains(second.String(), "hidden") {
		t.Fatal(second.String())
	}
}

func TestConcurrentChildrenAndGroups(t *testing.T) {
	var buffer bytes.Buffer
	runtime := newTestRuntime(t, Config{Output: &buffer})
	parent := runtime.Logger.With("component", "consumer")
	var workers sync.WaitGroup
	for worker := range 100 {
		workers.Go(func() { parent.With("worker", worker).WithGroup("message").Info("processed", "id", fmt.Sprint(worker)) })
	}
	workers.Wait()
	parent.Info("parent")
	records := decodeRecords(t, &buffer)
	if len(records) != 101 {
		t.Fatalf("record count = %d", len(records))
	}
	seen := make(map[float64]bool)
	for _, record := range records[:100] {
		worker := record["worker"].(float64)
		if seen[worker] {
			t.Fatalf("duplicate worker %v", worker)
		}
		seen[worker] = true
		message := record["message"].(map[string]any)
		if message["id"] != fmt.Sprint(int(worker)) {
			t.Fatalf("mixed attributes: %v", record)
		}
	}
	if _, ok := records[100]["worker"]; ok {
		t.Fatal("child attributes leaked")
	}
}

type closeTrackingWriter struct {
	bytes.Buffer
	closed bool
}

func (w *closeTrackingWriter) Close() error { w.closed = true; return nil }

func TestResourceOwnership(t *testing.T) {
	writer := &closeTrackingWriter{}
	runtime := newTestRuntime(t, Config{Output: writer})
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if writer.closed {
		t.Fatal("caller writer was closed")
	}
	filename := filepath.Join(t.TempDir(), "beanq.log")
	fileRuntime := newTestRuntime(t, Config{File: &FileConfig{Filename: filename}})
	fileRuntime.Logger.Info("saved")
	if err := fileRuntime.Close(); err != nil {
		t.Fatal(err)
	}
	if err := fileRuntime.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"msg":"saved"`)) {
		t.Fatal(string(data))
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, cfg := range []Config{
		{Format: "invalid"},
		{File: &FileConfig{}},
		{File: &FileConfig{Filename: "test.log", MaxSize: -1}},
		{File: &FileConfig{Filename: "test.log", MaxAge: -1}},
		{File: &FileConfig{Filename: "test.log", MaxBackups: -1}},
		{Output: &bytes.Buffer{}, File: &FileConfig{Filename: "test.log"}},
	} {
		if _, err := New(cfg); err == nil {
			t.Fatalf("accepted config: %+v", cfg)
		}
	}
}

func TestDefaultAndShutdownLogging(t *testing.T) {
	original := Default()
	processDefault := slog.Default()
	t.Cleanup(func() { SetDefault(original) })
	var buffer bytes.Buffer
	runtime := newTestRuntime(t, Config{Output: &buffer})
	SetDefault(runtime.Logger)
	if slog.Default() != processDefault {
		t.Fatal("process default changed")
	}
	collector := NewShutdownErrorCollector()
	ctx, cancel := context.WithCancel(WithShutdownCollector(context.Background(), collector))
	defer cancel()
	LogRuntimeError(ctx, errors.New("live error"))
	LogRuntimeError(ctx, context.Canceled)
	cancel()
	LogRuntimeError(ctx, errors.New("read partition 1: disconnected"))
	LogRuntimeError(ctx, errors.New("read partition 2: disconnected"))
	collector.Flush()
	collector.Flush()
	records := decodeRecords(t, &buffer)
	if len(records) != 2 || records[0]["error"] != "live error" || records[1]["count"] != float64(2) {
		t.Fatalf("records = %v", records)
	}
}
