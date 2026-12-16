package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/tool"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/cache"
	"github.com/spf13/cast"
)

type Gateway interface {
	Node(string) tool.IClient
	Snapshots(context.Context) ([]string, error)
	PodNames(context.Context) ([]string, error)
	QueueCount(context.Context) (int, error)
	Metrics(context.Context) (map[string]any, error)
}

type History interface {
	DocumentCount(context.Context, string) (int64, error)
	EventRuntimePercentiles(context.Context, time.Time, int64) (map[string]float64, error)
}

type Dashboard struct {
	source    Gateway
	history   History
	snapshots cache.Snapshot[any]
	pods      cache.Snapshot[[]string]
}

// Metrics exposes a real-time Redis snapshot for dashboard advanced metrics.
// Values that Redis cannot calculate are returned as null rather than mocked.
func (t *Dashboard) Metrics(w http.ResponseWriter, r *http.Request) {
	data, err := t.snapshots.Load(r.Context(), "metrics", 2*time.Second, t.LoadMetrics)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}

func (t *Dashboard) LoadMetrics(ctx context.Context) (any, error) {
	data, err := t.source.Metrics(ctx)
	if err != nil {
		return nil, err
	}
	latency := map[string]float64{}
	if t.history != nil {
		latency, _ = t.history.EventRuntimePercentiles(ctx, time.Now().Add(-15*time.Minute), 10000)
	}
	data["latency"] = latency
	return data, nil
}

func NewDashboard(source Gateway, history History) *Dashboard {
	return &Dashboard{source: source, history: history}
}

func (t *Dashboard) Nodes(w http.ResponseWriter, r *http.Request) {
	nodes := t.source.Node("").Nodes(r.Context())
	result, cancel := response.Get()
	defer cancel()
	result.Code = berror.SuccessCode
	result.Data = nodes

	_ = result.Json(w, http.StatusOK)
}

func (t *Dashboard) Info(w http.ResponseWriter, r *http.Request) {
	result, cancel := response.Get()
	defer cancel()
	eventName := cast.ToString(r.Context().Value(sse.EventName{}))

	tim := r.URL.Query().Get("duration")
	if tim == "" {
		tim = "10s"
	}
	tm, err := time.ParseDuration(tim)
	if err != nil || tm < time.Second || tm > 24*time.Hour {
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, "duration must be between 1s and 24h")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	defer flusher.Flush()

	_ = sse.Prepare(w)

	ctx := r.Context()

	// Read the latest 1000 change snapshots regardless of their age. Identical
	// idle snapshots are suppressed by the reporter, so duration-based filtering
	// could otherwise return an empty result even though the ZSET has data.
	queues, err := t.source.Snapshots(ctx)
	if err != nil {
		logger.Default().ErrorContext(ctx, "dashboard snapshots read failed", "error", err)
		result.Code = berror.InternalServerErrorCode
		result.Msg = "unable to load dashboard data"
		_ = result.EventMsg(w, eventName)
		flusher.Flush()
		return
	}
	newQueue := make([]any, 0, len(queues))
	for i := len(queues) - 1; i >= 0; i-- {
		var data any
		if err := json.NewDecoder(strings.NewReader(queues[i])).Decode(&data); err == nil {
			newQueue = append(newQueue, data)
		}
	}
	result.Code = "1111"
	result.Msg = "DONE"
	result.Data = newQueue
	_ = result.EventMsg(w, eventName)
	flusher.Flush()
}

func (t *Dashboard) Total(w http.ResponseWriter, r *http.Request) {
	result, cancel := response.Get()
	defer cancel()

	ctx := r.Context()

	nodeId := r.URL.Query().Get("nodeId")
	client := t.source.Node(nodeId)

	// all keys
	count, err := t.source.QueueCount(ctx)
	if err != nil {
		result.Code = berror.InternalServerErrorCode
		result.Msg = "unable to load dashboard data"
		_ = result.Json(w, http.StatusInternalServerError)
		return
	}

	// db size
	dbSize, err := client.DbSize(ctx)
	if err != nil {
		result.Code = berror.InternalServerErrorCode
		result.Msg = "unable to load dashboard data"
		_ = result.Json(w, http.StatusInternalServerError)
		return
	}

	// failed count
	if t.history == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
		return
	}
	failCount, err := t.history.DocumentCount(ctx, "failed")
	if err != nil {
		result.Code = berror.InternalServerErrorCode
		result.Msg = "unable to load dashboard data"
		_ = result.Json(w, http.StatusInternalServerError)
		return
	}
	// success count
	successCount, err := t.history.DocumentCount(ctx, "success")
	if err != nil {
		result.Code = berror.InternalServerErrorCode
		result.Msg = "unable to load dashboard data"
		_ = result.Json(w, http.StatusInternalServerError)
		return
	}
	result.Data = map[string]any{
		"queue_total":   count,
		"db_size":       dbSize,
		"num_cpu":       runtime.NumCPU(),
		"fail_count":    failCount,
		"success_count": successCount,
	}
	_ = result.Json(w, http.StatusOK)
}

func (t *Dashboard) Pods(w http.ResponseWriter, r *http.Request) {
	_ = sse.Data(w, r, sse.Name(r), sse.Options{InitialDelay: 500 * time.Millisecond, Interval: 10 * time.Second}, func(ctx context.Context) (any, error) {
		return t.pods.Load(ctx, "pods", 2*time.Second, func(sampleCtx context.Context) ([]string, error) {
			return t.source.PodNames(sampleCtx)
		})
	})
}
