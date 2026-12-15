package event

import (
	"errors"
	"testing"
)

func TestRetryProjection(t *testing.T) {
	record := map[string]any{"status": "failed", "id": "m", "topic": "orders", "channel": "c", "moodType": "delay", "payload": "{}", "uiRetry": "private", "_id": "private", "retry": 9}
	data, err := RetryData(record)
	if err != nil || data["status"] != "published" || data["retry"] != 0 || record["retry"] != 9 {
		t.Fatalf("result: %v %v", data, err)
	}
	for _, k := range []string{"_id", "uiRetry"} {
		if _, ok := data[k]; ok {
			t.Fatalf("unexpected field %s", k)
		}
	}
	record["moodType"] = "sequence_queue"
	if _, err := RetryData(record); !errors.Is(err, ErrUnsupportedType) {
		t.Fatal(err)
	}
}
