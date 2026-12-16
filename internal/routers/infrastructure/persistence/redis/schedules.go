package redisstore

import (
	"context"
	"strings"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
)

func (t *Queues) Schedules(ctx context.Context) (queue.List, error) {
	data := make(map[string][]Stream)
	for _, kind := range []struct {
		pattern   string
		sortedSet bool
	}{
		{"*:delay_stream:stream", false},
		{"*:*:*:delay_queue:scheduled*", true},
	} {
		keys, _, err := ScanKeys(ctx, t.client, RedisKeyPattern(t.prefix, kind.pattern), 0)
		if err != nil {
			return nil, err
		}
		sizes, err := BatchKeySizes(ctx, t.client, keys, kind.sortedSet)
		if err != nil {
			return nil, err
		}
		for i, key := range keys {
			parts := strings.Split(key, ":")
			if len(parts) < 4 {
				continue
			}
			mood := parts[3]
			if kind.sortedSet {
				mood = "delay"
			}
			channel, topic := strings.Trim(parts[1], "{}"), strings.Trim(parts[2], "{}")
			data[channel] = append(data[channel], Stream{Prefix: parts[0], Channel: channel, Topic: topic, MoodType: mood, State: "Run", Size: int(sizes[i])})
		}
	}
	return data, nil
}
