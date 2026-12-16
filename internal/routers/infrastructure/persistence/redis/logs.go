package redisstore

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/json"
	"github.com/retail-ai-inc/beanq/v4/internal/driver/bredis"
)

type Logs struct {
	client redis.UniversalClient
	prefix string
}

func NewLogs(client redis.UniversalClient, prefix string) *Logs {
	return &Logs{client: client, prefix: prefix}
}

func (t *Logs) List(ctx context.Context, kind string, gCursor uint64) (map[string]any, error) {
	matchStr := t.prefix + ":logs:" + kind
	data := make(map[string]any)
	count, err := t.client.ZCard(ctx, matchStr).Result()
	if err != nil {
		return nil, err
	}
	data["total"] = count

	keys, cursor, err := t.client.ZScan(ctx, matchStr, gCursor, "*", 10).Result()

	if err != nil {
		return nil, err
	}

	msgs := make([]*Msg, 0, len(keys)/2)
	for i := 0; i+1 < len(keys); i += 2 {
		m := new(Msg)
		if err := json.Unmarshal([]byte(keys[i]), m); err != nil {
			continue
		}
		m.Score = keys[i+1]
		msgs = append(msgs, m)
	}

	data["data"] = msgs
	data["cursor"] = cursor
	return data, nil
}

func (t *Logs) Delete(ctx context.Context, id, kind string) error {
	return t.client.ZRemRangeByScore(ctx, t.prefix+":logs:"+kind, id, id).Err()
}

func (t *Logs) Detail(ctx context.Context, id, msgType string) (map[string]any, error) {
	key := strings.Join([]string{t.prefix, "logs", msgType}, ":")

	pattern := "*" + RedisGlobLiteral(id) + "*"
	vals, _, err := t.client.ZScan(ctx, key, 0, pattern, 1).Result()
	if err != nil {
		return nil, err
	}
	if len(vals) == 0 {
		return nil, errors.New("record is empty")
	}

	m := make(map[string]any)
	if err := json.Unmarshal([]byte(vals[0]), &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (t *Logs) Retry(ctx context.Context, id, kind string) error {
	data, err := t.Detail(ctx, id, kind)
	if err != nil {
		return err
	}
	return bredis.NewSchedule(t.client, t.prefix, 100, 10, 20*time.Minute, nil).Publish(ctx, data)
}
