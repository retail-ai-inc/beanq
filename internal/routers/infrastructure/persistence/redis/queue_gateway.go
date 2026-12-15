package redisstore

import (
	"context"
	"sort"
	"strings"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
)

type Stream = queue.Stream
type Queues struct {
	client redis.UniversalClient
	prefix string
}

func NewQueues(client redis.UniversalClient, prefix string) *Queues { return &Queues{client, prefix} }
func (t *Queues) List(ctx context.Context) (queue.List, error) {
	client, prefix := t.client, t.prefix

	queues, _, err := ScanKeys(ctx, client, QueueKey(prefix), 0)
	if err != nil {
		return nil, err
	}

	streams := make([]Stream, 0, len(queues))
	keys := make([]string, 0, len(queues))
	partitioned := make([]bool, 0, len(queues))
	for _, key := range queues {
		if !OwnsRedisKey(key, prefix) {
			continue
		}
		stream, ok := partitionedQueueRoute(key, prefix)
		isPartitioned := ok
		if !ok {
			parts := strings.Split(key, ":")
			if len(parts) != 5 || parts[4] != "stream" || (parts[3] != "normal_stream" && parts[3] != "delay_stream") {
				continue
			}
			stream = Stream{Prefix: parts[0], Channel: strings.Trim(parts[1], "{}"), Topic: strings.Trim(parts[2], "{}"), MoodType: legacyQueueMoodType(parts[3]), State: "Run", Legacy: parts[3] == "normal_stream"}
		}
		keys = append(keys, key)
		streams = append(streams, stream)
		partitioned = append(partitioned, isPartitioned)
	}
	sizes, err := BatchKeySizes(ctx, client, keys, false)
	if err != nil {
		return nil, err
	}
	data := make(map[string][]Stream)
	combined := make(map[string]Stream)
	for i, stream := range streams {
		stream.Size = int(sizes[i])
		if partitioned[i] {
			key := stream.Channel + "\x00" + stream.Topic + "\x00" + stream.MoodType
			current := combined[key]
			if current.Partitions == 0 {
				current = stream
				current.Size = 0
			}
			current.Size += stream.Size
			current.Partitions++
			combined[key] = current
		} else {
			data[stream.Channel] = append(data[stream.Channel], stream)
		}
	}
	for _, stream := range combined {
		data[stream.Channel] = append(data[stream.Channel], stream)
	}
	return data, nil
}

func QueueKey(prefix string) string {
	return RedisKeyPattern(prefix, "*:stream*")
}

func (t *Queues) Messages(ctx context.Context, route queue.Route, limit int) ([]queue.Message, error) {
	client, prefix := t.client, t.prefix
	pattern := RedisKeyPattern(prefix, strings.Join([]string{RedisGlobLiteral(route.Channel), RedisGlobLiteral(route.Topic), "*", "normal_queue", "stream*"}, ":"))
	keys, _, err := ScanKeys(ctx, client, pattern, 0)
	if err != nil {
		return nil, err
	}
	messages := make([]queue.Message, 0, limit)
	for start := 0; start < len(keys); start += RedisBatchSize {
		end := min(start+RedisBatchSize, len(keys))
		commands := make([]*redis.XMessageSliceCmd, 0, end-start)
		_, err := client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
			for _, key := range keys[start:end] {
				commands = append(commands, pipe.XRangeN(ctx, key, "-", "+", int64(limit)))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for j, cmd := range commands {
			batch, err := cmd.Result()
			if err != nil {
				return nil, err
			}
			for i := range batch {
				if batch[i].Values == nil {
					batch[i].Values = make(map[string]any)
				}
				batch[i].Values["partition"] = partitionFromStreamKey(keys[start+j])
				messages = append(messages, queue.Message{ID: batch[i].ID, Values: batch[i].Values})
			}

			sort.SliceStable(messages, func(i, j int) bool { return CompareStreamID(messages[i].ID, messages[j].ID) < 0 })
			if len(messages) > limit {
				messages = messages[:limit]
			}
		}
	}
	return messages, nil
}
