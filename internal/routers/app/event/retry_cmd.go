package event

import (
	"context"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
	"github.com/rs/xid"
)

type Publish func(context.Context, map[string]any) error

type InvalidMessage struct{ error }

type Retry struct {
	store   domain.RetryGateway
	publish Publish
}

func NewRetry(store domain.RetryGateway, publish Publish) *Retry {
	return &Retry{store: store, publish: publish}
}

func (c *Retry) Execute(ctx context.Context, id, kind string) error {
	store := c.store
	record, err := store.Find(ctx, id, kind)
	if err != nil {
		return err
	}
	data, err := domain.RetryData(record)
	if err != nil {
		return InvalidMessage{err}
	}
	if kind == bstatus.Logic {
		allowed, err := store.EventRetryCheck(ctx, data["id"].(string))
		if err != nil {
			return err
		}
		if !allowed {
			return domain.ErrSucceeded
		}
	}
	token := xid.New().String()
	record, err = store.Claim(ctx, id, kind, token)
	if err != nil {
		return err
	}
	// Revalidate the atomic claim. Only pre-publication failures can safely release it.
	data, err = domain.RetryData(record)
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if releaseErr := store.ReleaseEventRetry(cleanup, id, kind, token); releaseErr != nil {
			return releaseErr
		}
		return InvalidMessage{err}
	}
	if err := c.publish(ctx, data); err != nil {
		return domain.ErrUncertain
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := store.CompleteEventRetry(cleanup, id, kind, token); err != nil {
		return domain.ErrIncomplete
	}
	return nil
}
