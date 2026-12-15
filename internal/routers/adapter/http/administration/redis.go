package administration

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/tool"
	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/cache"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
)

type RedisGateway interface {
	Node(string) tool.IClient
	Keys(context.Context, uint64, string) ([]string, uint64, error)
	Delete(context.Context, string) (int64, error)
}

type ConfigGateway interface {
	ConfigInfo(context.Context) (*capture.Config, error)
	AddConfig(context.Context, *capture.Config) error
}

type RedisInfo struct {
	keys      RedisGateway
	config    ConfigGateway
	snapshots cache.Snapshot[tool.InfoSnapshot]
}

func NewRedisInfo(keys RedisGateway, config ConfigGateway) *RedisInfo {
	return &RedisInfo{keys: keys, config: config}
}

func (t *RedisInfo) Info(w http.ResponseWriter, r *http.Request) {
	nodeID := r.Header.Get("nodeId")
	client := t.keys.Node(nodeID)
	_ = sse.Data(w, r, sse.Name(r), sse.Options{InitialDelay: 300 * time.Millisecond, Interval: 10 * time.Second}, func(ctx context.Context) (any, error) {
		snapshot, err := t.snapshots.Load(ctx, nodeID, 2*time.Second, client.Snapshot)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"info": snapshot.Info, "commands": snapshot.Commands, "clients": snapshot.Clients,
			"stats": snapshot.Stats, "keyspace": snapshot.Keyspace, "memory": snapshot.Memory,
		}, nil
	})
}

func (t *RedisInfo) Monitor(w http.ResponseWriter, r *http.Request) {
	client := t.keys.Node(r.Header.Get("nodeId"))
	_ = sse.Data(w, r, sse.Name(r), sse.Options{InitialDelay: time.Second, Interval: time.Second}, func(ctx context.Context) (any, error) {
		str, err := client.Monitor(ctx)
		if err != nil {
			return nil, err
		}
		str = strings.ReplaceAll(str, "MONITOR:", "")
		if strings.TrimSpace(str) == "OK" {
			return nil, sse.ErrSkipEvent
		}
		return fmt.Sprintf("Time:%s,Command:%s", time.Now(), str), nil
	})
}

func (t *RedisInfo) Keys(w http.ResponseWriter, r *http.Request) {
	cursor, err := strconv.ParseUint(r.URL.Query().Get("cursor"), 10, 64)
	if r.URL.Query().Get("cursor") == "" {
		cursor = 0
		err = nil
	}
	if err != nil {
		reply.BadRequest(w, errors.New("cursor must be an unsigned integer"))
		return
	}
	pattern := r.URL.Query().Get("pattern")
	if pattern == "" {
		pattern = "*"
	}
	keys, next, err := t.keys.Keys(r.Context(), cursor, pattern)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, map[string]any{"data": keys, "nextCursor": next})
}

func (t *RedisInfo) DeleteKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	result, err := t.keys.Delete(r.Context(), key)
	if errors.Is(err, redisstore.ErrOutsidePrefix) {
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, "key is outside the configured prefix")
		return
	}

	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, result)
}

func (t *RedisInfo) Config(w http.ResponseWriter, r *http.Request) {
	if t.config == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
		return
	}

	var config capture.Config
	if err := request.DecodeJSONBody(w, r, &config, false); err != nil {
		reply.BadRequest(w, err)
		return
	}

	if err := t.config.AddConfig(r.Context(), &config); err != nil {
		reply.StorageError(w, r, err)
		return
	}

	reply.Success(w, nil)
}

func (t *RedisInfo) ConfigInfo(w http.ResponseWriter, r *http.Request) {
	if t.config == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
		return
	}

	result, err := t.config.ConfigInfo(r.Context())
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, result)
}
