package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	dashhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/dashboard"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
)

type inspectionHook struct {
	process func(redis.Cmder) error
	batches []int
}

func (h *inspectionHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) { return next(ctx, network, addr) }
}

func (h *inspectionHook) ProcessHook(_ redis.ProcessHook) redis.ProcessHook {
	return func(_ context.Context, cmd redis.Cmder) error { err := h.process(cmd); cmd.SetErr(err); return err }
}

func (h *inspectionHook) ProcessPipelineHook(_ redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(_ context.Context, commands []redis.Cmder) error {
		h.batches = append(h.batches, len(commands))
		var first error
		for _, cmd := range commands {
			err := h.process(cmd)
			cmd.SetErr(err)
			if first == nil {
				first = err
			}
		}
		return first
	}
}

func inspectionClient(t *testing.T, fn func(redis.Cmder) error) (*redis.Client, *inspectionHook) {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: "unused:6379", MaintNotificationsConfig: &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}})
	hook := &inspectionHook{process: fn}
	client.AddHook(hook)
	t.Cleanup(func() { _ = client.Close() })
	return client, hook
}

func TestScanDeduplicatesAndSorts(t *testing.T) {
	calls := 0
	client, _ := inspectionClient(t, func(cmd redis.Cmder) error {
		calls++
		scan := cmd.(*redis.ScanCmd)
		if calls == 1 {
			scan.SetVal([]string{"b", "a"}, 1)
		} else {
			scan.SetVal([]string{"b", "c"}, 0)
		}
		return nil
	})
	keys, cursor, err := redisstore.ScanKeys(context.Background(), client, "*", 0)
	if err != nil || cursor != 0 || !reflect.DeepEqual(keys, []string{"a", "b", "c"}) {
		t.Fatalf("keys=%v cursor=%d err=%v", keys, cursor, err)
	}
}

func TestScanDoesNotSilentlyTruncateCountHintOvershoot(t *testing.T) {
	client, _ := inspectionClient(t, func(cmd redis.Cmder) error { cmd.(*redis.ScanCmd).SetVal([]string{"a", "b", "c"}, 0); return nil })
	keys, _, err := redisstore.ScanKeys(context.Background(), client, "*", 2)
	if !errors.Is(err, redisstore.ErrScanBudget) || keys != nil {
		t.Fatalf("keys=%v err=%v", keys, err)
	}
}

func TestSparseScanStopsAtCallBudget(t *testing.T) {
	calls := 0
	client, _ := inspectionClient(t, func(cmd redis.Cmder) error { calls++; cmd.(*redis.ScanCmd).SetVal(nil, 1); return nil })
	_, _, err := redisstore.ScanKeys(context.Background(), client, "*", 0)
	if !errors.Is(err, redisstore.ErrScanBudget) || calls != redisstore.MaxScanCalls {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestQueueInfoPipelinesLengthsAndSkipsForeignAndAuxiliaryKeys(t *testing.T) {
	keys := []string{
		"beanq:orders:created:{beanq-normal-v2:hash:p000}:normal_queue:stream000",
		"beanq:orders:created:{beanq-normal-v2:hash:p001}:normal_queue:stream001",
		"beanq:{legacy:topic}:delay_stream:stream",
		"beanq:orders:created:{beanq-normal-v2:hash:p000}:normal_queue:stream000:dead_letter_lock",
		"other:{channel:topic}:normal_stream:stream",
	}
	queried := []string{}
	client, hook := inspectionClient(t, func(cmd redis.Cmder) error {
		switch typed := cmd.(type) {
		case *redis.ScanCmd:
			typed.SetVal(keys, 0)
		case *redis.IntCmd:
			queried = append(queried, fmt.Sprint(cmd.Args()[1]))
			typed.SetVal(3)
		default:
			return fmt.Errorf("unexpected command %s", cmd.Name())
		}
		return nil
	})
	result, err := redisstore.NewQueues(client, "beanq").List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	data := result
	if len(queried) != 3 || !reflect.DeepEqual(hook.batches, []int{3}) {
		t.Fatalf("queried=%v batches=%v", queried, hook.batches)
	}
	if data["orders"][0].Size != 6 || data["orders"][0].Partitions != 2 || data["legacy"][0].Size != 3 {
		t.Fatal(data)
	}
}

func TestLengthPipelineHasBoundedBatchSize(t *testing.T) {
	client, hook := inspectionClient(t, func(cmd redis.Cmder) error { cmd.(*redis.IntCmd).SetVal(7); return nil })
	keys := make([]string, redisstore.RedisBatchSize*2+1)
	for i := range keys {
		keys[i] = fmt.Sprint(i)
	}
	values, err := redisstore.BatchKeySizes(context.Background(), client, keys, true)
	if err != nil || len(values) != len(keys) || !reflect.DeepEqual(hook.batches, []int{128, 128, 1}) {
		t.Fatalf("err=%v values=%d batches=%v", err, len(values), hook.batches)
	}
}

func TestReadPipelinePropagatesAuthorizationAndConnectionErrors(t *testing.T) {
	for _, failure := range []error{errors.New("NOAUTH Authentication required"), errors.New("connection reset")} {
		client, _ := inspectionClient(t, func(redis.Cmder) error { return failure })
		err := redisstore.ReadBatches(context.Background(), client, 1, func(pipe redis.Pipeliner, start, end int) { pipe.LLen(context.Background(), "key") })
		if !errors.Is(err, failure) {
			t.Fatalf("got=%v want=%v", err, failure)
		}
	}
}

func TestScanBudgetErrorIsVisibleToClient(t *testing.T) {
	w := httptest.NewRecorder()
	reply.StorageError(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil), redisstore.ErrScanBudget)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "scan budget") {
		t.Fatal(w.Body.String())
	}
}

func TestHTMLErrorEscapesTextAndSetsStatusBeforeBody(t *testing.T) {
	w := httptest.NewRecorder()
	reply.ReturnHtml(w, "<script>alert(1)</script>")
	if w.Code != 500 || strings.Contains(w.Body.String(), "<script>") || !strings.Contains(w.Body.String(), "&lt;script&gt;") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestDashboardHotKeysSelectsLargestTwentyAcrossScan(t *testing.T) {
	keys := make([]string, 32)
	for i := range keys {
		keys[i] = fmt.Sprintf("beanq:channel:topic:{partition}:sequence_queue:stream000:order:%02d:list", i+1)
	}
	client, hook := inspectionClient(t, func(cmd redis.Cmder) error {
		switch typed := cmd.(type) {
		case *redis.ScanCmd:
			pattern := fmt.Sprint(cmd.Args()[3])
			if strings.Contains(pattern, "sequence_queue") {
				typed.SetVal(keys, 0)
			} else {
				typed.SetVal(nil, 0)
			}
		case *redis.IntCmd:
			parts := strings.Split(fmt.Sprint(cmd.Args()[1]), ":")
			n, _ := strconv.ParseInt(parts[7], 10, 64)
			typed.SetVal(n)
		default:
			return fmt.Errorf("unexpected command %s", cmd.Name())
		}
		return nil
	})
	dashboard := dashhttp.NewDashboard(redisstore.NewOperations(client, "beanq"), nil)
	result, err := dashboard.LoadMetrics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	rows := result.(map[string]any)["sequenceHotKeys"].([]map[string]any)
	if len(rows) != 20 || rows[0]["listLen"] != int64(32) || rows[19]["listLen"] != int64(13) {
		t.Fatal(rows)
	}
	if !reflect.DeepEqual(hook.batches, []int{32}) {
		t.Fatal(hook.batches)
	}
}
