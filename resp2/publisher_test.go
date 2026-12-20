package resp2

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
	beanq "github.com/retail-ai-inc/beanq/v4"
	public "github.com/retail-ai-inc/beanq/v4/internal"
	"github.com/retail-ai-inc/beanq/v4/internal/btype"
)

type recordingBroker struct{ messages chan map[string]any }

func (b *recordingBroker) Enqueue(_ context.Context, data map[string]any) error {
	b.messages <- data
	return nil
}
func (*recordingBroker) Consume(context.Context, btype.MoodType, string, string, public.CallbackWithRetry) error {
	return nil
}
func (*recordingBroker) WaitingAck(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}

// Exercise the complete wire -> command -> existing Beanq API -> broker path
// with a production Redis client, without requiring an external Redis service.
func TestRedisClientBeanqAdapterConcurrent(t *testing.T) {
	const count = 12
	broker := &recordingBroker{messages: make(chan map[string]any, count)}
	client := beanq.New(&beanq.BeanqConfig{}, beanq.WithBroker(broker))
	defer client.Close()
	publisher, err := NewBeanqPublisher(client)
	if err != nil {
		t.Fatal(err)
	}
	conn, _ := startTestServer(t, publisher, nil)
	rdb := redis.NewClient(&redis.Options{Addr: conn.RemoteAddr().String(), Password: "secret", Protocol: 2, MaxRetries: -1, DisableIdentity: true})
	defer rdb.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("id-%d", i)
			var args []any
			switch i % 3 {
			case 0:
				args = []any{"BQ.PUBLISH", "c", "t", "payload", "ID", id}
			case 1:
				args = []any{"BQ.PUBLISHAT", "c", "t", "1793440800000", "payload", "PRIORITY", "9", "ID", id}
			case 2:
				args = []any{"BQ.PUBLISHSEQ", "c", "t", "order", "payload", "ID", id}
			}
			got, err := rdb.Do(ctx, args...).Text()
			if err != nil || got != id {
				t.Errorf("id=%s got=%s err=%v", id, got, err)
			}
		}(i)
	}
	wg.Wait()
	if len(broker.messages) != count {
		t.Fatalf("messages=%d", len(broker.messages))
	}
	seen := map[string]bool{}
	for i := 0; i < count; i++ {
		m := <-broker.messages
		id := fmt.Sprint(m["id"])
		if seen[id] {
			t.Errorf("duplicate ID %s", id)
		}
		seen[id] = true
		if m["channel"] != "c" || m["topic"] != "t" || m["payload"] != "payload" {
			t.Errorf("bad message: %v", m)
		}
		index, err := strconv.Atoi(strings.TrimPrefix(id, "id-"))
		if err != nil {
			t.Fatal(err)
		}
		wantMode := []btype.MoodType{btype.NORMAL, btype.DELAY, btype.SEQUENCE_QUEUE}[index%3]
		if m["moodType"] != wantMode {
			t.Errorf("id=%s mode=%v want=%v", id, m["moodType"], wantMode)
		}
		if index%3 == 1 && m["priority"] != float64(9) {
			t.Errorf("delay priority=%v", m["priority"])
		}
		if index%3 == 2 && m["orderKey"] != "order" {
			t.Errorf("orderKey=%v", m["orderKey"])
		}
	}
}
