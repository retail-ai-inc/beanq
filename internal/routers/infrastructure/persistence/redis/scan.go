package redisstore

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	maxScanKeys    = 10000
	MaxScanCalls   = 2000
	RedisBatchSize = 128
)

var ErrScanBudget = errors.New("Redis scan budget exceeded")

// ScanKeys deduplicates SCAN results and never presents a truncated scan as complete.
// The cursor is informational; callers needing paging should use the keys endpoint.
func ScanKeys(ctx context.Context, client redis.UniversalClient, pattern string, limit int64) ([]string, uint64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	budget := int64(maxScanKeys)
	if limit > 0 && limit < budget {
		budget = limit
	}
	keys := make([]string, 0)
	seen := make(map[string]struct{})
	var cursor uint64
	for call := 0; call < MaxScanCalls; call++ {
		if err := ctx.Err(); err != nil {
			return nil, cursor, err
		}
		batch, next, err := client.Scan(ctx, cursor, pattern, 250).Result()
		if err != nil {
			return nil, cursor, err
		}
		cursor = next
		for _, key := range batch {
			if _, ok := seen[key]; ok {
				continue
			}
			if int64(len(keys)) >= budget {
				return nil, cursor, ErrScanBudget
			}
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
		if cursor == 0 {
			sort.Strings(keys)
			return keys, 0, nil
		}
	}
	return nil, cursor, ErrScanBudget
}
