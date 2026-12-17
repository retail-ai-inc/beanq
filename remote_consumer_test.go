package beanq

import (
	"context"
	"testing"

	public "github.com/retail-ai-inc/beanq/v4/internal"
	"github.com/retail-ai-inc/beanq/v4/internal/btype"
)

type remoteTestBroker struct {
	kind   btype.MoodType
	marked bool
}

func (*remoteTestBroker) Enqueue(context.Context, map[string]any) error { return nil }
func (*remoteTestBroker) WaitingAck(context.Context, string, string, string) (map[string]string, error) {
	return nil, nil
}
func (b *remoteTestBroker) Consume(ctx context.Context, kind btype.MoodType, channel, topic string, h public.CallbackWithRetry) error {
	b.kind = kind
	marker, ok := h.(interface{ ConsumerContext() context.Context })
	b.marked = ok && marker.ConsumerContext() == ctx
	_, err := h.Handle(ctx, map[string]any{"id": "id", "channel": channel, "topic": topic, "payload": "x"})
	return err
}

func TestConsumeRemoteReusesCallbackAndValidatesMode(t *testing.T) {
	b := &remoteTestBroker{}
	c := New(&BeanqConfig{}, WithBroker(b))
	defer c.Close()
	h := DefaultHandle{DoHandle: func(_ context.Context, m *Message) error {
		if m.Id != "id" || m.Payload != "x" {
			t.Errorf("message=%+v", m)
		}
		return nil
	}}
	for _, test := range []struct {
		mode string
		kind btype.MoodType
	}{{"normal", btype.NORMAL}, {"delay", btype.DELAY}, {"sequence", btype.SEQUENCE_QUEUE}} {
		if err := c.ConsumeRemote(context.Background(), test.mode, "c", "t", h); err != nil {
			t.Fatal(err)
		}
		if b.kind != test.kind || !b.marked {
			t.Fatalf("broker=%+v", b)
		}
	}
	if err := c.ConsumeRemote(context.Background(), "unknown", "c", "t", h); err == nil {
		t.Fatal("invalid mode accepted")
	}
}
