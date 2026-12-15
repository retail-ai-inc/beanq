package publisher

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/internal/btype"
	"github.com/retail-ai-inc/beanq/v4/internal/driver/bredis"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

type Factory func(string) Queue

func NewFactory(client redis.UniversalClient, prefix string) Factory {
	return func(queueType string) Queue {
		switch queueType {
		case string(btype.DELAY):
			return bredis.NewSchedule(client, prefix, 100, 10, 20*time.Minute, nil)
		case string(btype.NORMAL):
			return bredis.NewNormal(client, prefix, 2000, 100, 10, 20*time.Minute, nil)
		default:
			return nil
		}
	}
}

func Publish(ctx context.Context, data map[string]any, factory Factory) error {
	queueType, ok := data["moodType"].(string)
	if !ok || queueType == "" {
		return errors.New("moodType must be a string")
	}
	publisher := factory(queueType)
	if publisher == nil {
		return fmt.Errorf("%w: %s", event.ErrUnsupportedType, queueType)
	}
	return publisher.Publish(ctx, data)
}
