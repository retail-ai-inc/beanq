package resp2

import (
	"context"
	"errors"
	"time"

	beanq "github.com/retail-ai-inc/beanq/v4"
)

type Mode string

const (
	Normal   Mode = "normal"
	Delay    Mode = "delay"
	Sequence Mode = "sequence"
)

type PublishRequest struct {
	Mode                         Mode
	Channel, Topic, ID, OrderKey string
	Payload                      []byte
	ExecuteAt                    time.Time
	Priority                     int
}

// Publisher is the adapter boundary; implementations must honor context and be
// safe for simultaneous calls. Returning success means accepted, not consumed.
type Publisher interface {
	Publish(context.Context, PublishRequest) (string, error)
}

// BeanqPublisher reuses a client without changing its configuration or owning it.
type BeanqPublisher struct{ client *beanq.Client }

func NewBeanqPublisher(client *beanq.Client) (*BeanqPublisher, error) {
	if client == nil {
		return nil, errors.New("beanq client is required")
	}
	return &BeanqPublisher{client: client}, nil
}

func (p *BeanqPublisher) Publish(ctx context.Context, req PublishRequest) (string, error) {
	bq := p.client.BQ().WithContext(ctx).SetId(req.ID)
	var err error
	switch req.Mode {
	case Normal:
		err = bq.Publish(req.Channel, req.Topic, req.Payload)
	case Delay:
		err = bq.Priority(float64(req.Priority)).PublishAtTime(req.Channel, req.Topic, req.Payload, req.ExecuteAt)
	case Sequence:
		err = bq.PublishSequence(req.Channel, req.Topic, req.OrderKey, req.Payload).Error()
	default:
		return "", errors.New("unsupported publish mode")
	}
	return bq.GetId(), err
}
