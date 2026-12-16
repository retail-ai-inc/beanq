package redisstore

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/tool"
	"github.com/retail-ai-inc/beanq/v4/internal/driver/bredis"
)

type Operations struct {
	client redis.UniversalClient
	prefix string
}

func NewOperations(client redis.UniversalClient, prefix string) *Operations {
	return &Operations{client, prefix}
}

func (o *Operations) Clients(ctx context.Context, node string) ([]map[string]any, error) {
	return tool.ClientFac(o.client, o.prefix, node).ClientList(ctx)
}

func (o *Operations) Pods(ctx context.Context) ([]string, error) {
	key := o.prefix + ":" + tool.BeanqHostName
	if err := bredis.PruneHostNameZSet(ctx, o.client, key, "", time.Now()); err != nil {
		return nil, err
	}
	return o.client.ZRange(ctx, key, 0, -1).Result()
}

var ErrOutsidePrefix = errors.New("key is outside the configured prefix")

func (o *Operations) Keys(ctx context.Context, cursor uint64, pattern string) ([]string, uint64, error) {
	return o.client.Scan(ctx, cursor, RedisKeyPattern(o.prefix, pattern), 100).Result()
}

func (o *Operations) Delete(ctx context.Context, key string) (int64, error) {
	if !OwnsRedisKey(key, o.prefix) {
		return 0, ErrOutsidePrefix
	}
	return o.client.Del(ctx, key).Result()
}

func (o *Operations) NodeID(ctx context.Context) string {
	return tool.ClientFac(o.client, o.prefix, "").NodeId(ctx)
}

func (o *Operations) Node(node string) tool.IClient { return tool.ClientFac(o.client, o.prefix, node) }

func (o *Operations) Snapshots(ctx context.Context) ([]string, error) {
	return o.client.ZRevRange(ctx, o.prefix+":dashboard_total", 0, 999).Result()
}

func (o *Operations) PodNames(ctx context.Context) ([]string, error) {
	return o.client.ZRange(ctx, o.prefix+":"+tool.BeanqHostName, 0, -1).Result()
}

func (o *Operations) QueueCount(ctx context.Context) (int, error) {
	keys, _, err := ScanKeys(ctx, o.client, RedisGlobLiteral(o.prefix)+":*:stream*", 0)
	return len(keys), err
}
