package redisstore

import (
	"context"
	"errors"
	"strings"

	"github.com/redis/go-redis/v9"
)

func BatchKeySizes(ctx context.Context, client redis.UniversalClient, keys []string, sortedSet bool) ([]int64, error) {
	sizes := make([]int64, 0, len(keys))
	for start := 0; start < len(keys); start += RedisBatchSize {
		end := min(start+RedisBatchSize, len(keys))
		commands := make([]*redis.IntCmd, 0, end-start)
		_, err := client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
			for _, key := range keys[start:end] {
				if sortedSet {
					commands = append(commands, pipe.ZCard(ctx, key))
				} else {
					commands = append(commands, pipe.XLen(ctx, key))
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for _, cmd := range commands {
			n, err := cmd.Result()
			if err != nil {
				return nil, err
			}
			sizes = append(sizes, n)
		}
	}
	return sizes, nil
}

// ReadBatches tolerates SCAN races, but propagates connection, authorization and other errors.
func ReadBatches(ctx context.Context, client redis.UniversalClient, count int, enqueue func(redis.Pipeliner, int, int)) error {
	for start := 0; start < count; start += RedisBatchSize {
		end := min(start+RedisBatchSize, count)
		commands, err := client.Pipelined(ctx, func(pipe redis.Pipeliner) error { enqueue(pipe, start, end); return nil })
		if len(commands) == 0 && err != nil {
			return err
		}
		for _, cmd := range commands {
			if err := cmd.Err(); err != nil && !strings.HasPrefix(err.Error(), "WRONGTYPE") && err.Error() != "ERR no such key" && !errors.Is(err, redis.Nil) {
				return err
			}
		}
	}
	return nil
}
