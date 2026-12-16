package event

import (
	"errors"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
)

var ErrUnsupportedType = errors.New("queue type does not support retry")

func RetryData(record map[string]any) (map[string]any, error) {
	if record["status"] != bstatus.StatusFailed {
		return nil, errors.New("only failed records can be retried")
	}
	// Explicitly copy queue message fields; never forward database or retry-control metadata.
	data := make(map[string]any)
	for _, key := range []string{"id", "channel", "topic", "moodType", "payload", "group", "expireTime", "delay", "delayTime", "maxRetry", "retryInterval", "tenantCode", "executeTime", "priority", "maxLen", "timeToRun", "timeToRunLimit"} {
		if value, ok := record[key]; ok {
			data[key] = value
		}
	}
	for _, key := range []string{"id", "channel", "topic", "moodType"} {
		if value, ok := data[key].(string); !ok || value == "" {
			return nil, errors.New("record has invalid " + key)
		}
	}
	if data["moodType"] != "normal" && data["moodType"] != "delay" {
		return nil, ErrUnsupportedType
	}
	if _, ok := data["payload"].(string); !ok {
		return nil, errors.New("record has invalid payload")
	}
	data["addTime"], data["retry"], data["deadLetterRetry"], data["status"] = time.Now(), 0, 0, bstatus.StatusPublished
	return data, nil
}
