package redisstore

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func (o *Operations) Metrics(ctx context.Context) (map[string]any, error) {
	client, prefix := o.client, o.prefix
	keys, _, err := ScanKeys(ctx, client, QueueKey(prefix), 0)
	if err != nil {
		return nil, err
	}
	groups := make([]map[string]any, 0)
	delayRows := make([]map[string]any, 0)
	sequenceRows := make([]map[string]any, 0, 20)
	var lagTotal int64
	metrics := map[string]int64{}
	for _, name := range []string{"published", "success", "failed"} {
		// Metric counters are stored in minute buckets. Read the newest bucket
		// so requests made after a minute rollover still return the last sample.
		keys, _, scanErr := ScanKeys(ctx, client, RedisKeyPattern(prefix, "metrics:"+name+":*"), 0)
		if scanErr != nil {
			return nil, scanErr
		}
		var latestKey string
		var latestBucket int64
		for _, key := range keys {
			bucket, parseErr := strconv.ParseInt(key[strings.LastIndexByte(key, ':')+1:], 10, 64)
			if parseErr == nil && (latestKey == "" || bucket > latestBucket) {
				latestKey, latestBucket = key, bucket
			}
		}
		if scanErr == nil && latestKey != "" {
			if n, getErr := client.Get(ctx, latestKey).Int64(); getErr == nil {
				metrics[name] = n
			}
		}
	}
	groupCommands := make([]*redis.XInfoGroupsCmd, len(keys))
	if err := ReadBatches(ctx, client, len(keys), func(pipe redis.Pipeliner, start, end int) {
		for i := start; i < end; i++ {
			groupCommands[i] = pipe.XInfoGroups(ctx, keys[i])
		}
	}); err != nil {
		return nil, err
	}
	for i, cmd := range groupCommands {
		info, err := cmd.Result()
		if err != nil {
			continue
		}
		for _, g := range info {
			groups = append(groups, map[string]any{"stream": keys[i], "group": g.Name, "members": g.Consumers, "pending": g.Pending, "lag": g.Lag})
			if g.Lag > 0 {
				lagTotal += g.Lag
			}
		}
	}

	scheduledKeys, _, scanErr := ScanKeys(ctx, client, RedisKeyPattern(prefix, "*:*:*:delay_queue:scheduled*"), 0)
	if scanErr != nil {
		return nil, scanErr
	}
	totalCommands := make([]*redis.IntCmd, len(scheduledKeys))
	dueCommands := make([]*redis.IntCmd, len(scheduledKeys))
	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	if err := ReadBatches(ctx, client, len(scheduledKeys), func(pipe redis.Pipeliner, start, end int) {
		for i := start; i < end; i++ {
			totalCommands[i] = pipe.ZCard(ctx, scheduledKeys[i])
			dueCommands[i] = pipe.ZCount(ctx, scheduledKeys[i], "-inf", now)
		}
	}); err != nil {
		return nil, err
	}
	for i, key := range scheduledKeys {
		parts := strings.Split(key, ":")
		if len(parts) < 6 {
			continue
		}
		total, totalErr := totalCommands[i].Result()
		due, dueErr := dueCommands[i].Result()
		if totalErr != nil || dueErr != nil {
			continue
		}
		delayRows = append(delayRows, map[string]any{"channel": strings.Trim(parts[1], "{}"), "topic": strings.Trim(parts[2], "{}"), "scheduled": total, "dueWaiting": due})
	}

	// Sequence order lists are bounded to the largest 20 lists for dashboard use.
	orderKeys, _, scanErr := ScanKeys(ctx, client, RedisKeyPattern(prefix, "*:*:*:sequence_queue:*:order:*:list"), 0)
	if scanErr != nil {
		return nil, scanErr
	}
	lengthCommands := make([]*redis.IntCmd, len(orderKeys))
	if err := ReadBatches(ctx, client, len(orderKeys), func(pipe redis.Pipeliner, start, end int) {
		for i := start; i < end; i++ {
			lengthCommands[i] = pipe.LLen(ctx, orderKeys[i])
		}
	}); err != nil {
		return nil, err
	}
	for i, key := range orderKeys {
		length, err := lengthCommands[i].Result()
		if err != nil || length == 0 {
			continue
		}
		parts := strings.Split(key, ":")
		if len(parts) < 9 {
			continue
		}
		sequenceRows = append(sequenceRows, map[string]any{"channel": parts[1], "topic": parts[2], "partition": parts[5], "orderKey": parts[7], "listLen": length, "ok": true})
	}
	sort.SliceStable(sequenceRows, func(i, j int) bool { return sequenceRows[i]["listLen"].(int64) > sequenceRows[j]["listLen"].(int64) })
	if len(sequenceRows) > 20 {
		sequenceRows = sequenceRows[:20]
	}

	return map[string]any{"sampledAt": time.Now().UnixMilli(), "consumerGroups": groups, "lagTotal": lagTotal, "delayQueues": delayRows, "sequenceHotKeys": sequenceRows, "minute": metrics}, nil
}
