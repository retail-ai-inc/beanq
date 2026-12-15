package mongostore

import (
	"context"
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RetryStore interface {
	EventRetryCheck(context.Context, string) (bool, error)
	ScopedEvent(context.Context, string, string) (bson.M, error)
	ClaimEventRetry(context.Context, string, string, string) (bson.M, error)
	ReleaseEventRetry(context.Context, string, string, string) error
	CompleteEventRetry(context.Context, string, string, string) error
}

type Retries struct{ RetryStore }

func (s Retries) Find(ctx context.Context, id, kind string) (map[string]any, error) {
	record, err := s.ScopedEvent(ctx, id, kind)
	return normalize(record), eventError(err)
}

func (s Retries) Claim(ctx context.Context, id, kind, token string) (map[string]any, error) {
	record, err := s.ClaimEventRetry(ctx, id, kind, token)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, event.ErrClaimed
	}
	return normalize(record), eventError(err)
}

func normalize(record bson.M) map[string]any {
	out := make(map[string]any, len(record))
	for k, v := range record {
		if date, ok := v.(bson.DateTime); ok {
			v = date.Time()
		}
		out[k] = v
	}
	return out
}

type EventGateway struct{ db *bmongo.BMongo }

func NewEventGateway(db *bmongo.BMongo) event.Gateway {
	if db == nil {
		return nil
	}
	return EventGateway{db}
}

func eventError(err error) error {
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return event.ErrNotFound
	case errors.Is(err, bmongo.ErrInvalidEventID):
		return event.ErrInvalidID
	default:
		return err
	}
}

func (g EventGateway) List(ctx context.Context, f event.Filter, page, size int64) ([]event.Record, float64, error) {
	rows, total, err := g.db.EventLogs(ctx, f.Fields(), page, size)
	return documents(rows), total, eventError(err)
}

func (g EventGateway) Detail(ctx context.Context, id, kind string) (event.Record, error) {
	row, err := g.db.ScopedEvent(ctx, id, kind)
	return row, eventError(err)
}

func (g EventGateway) Delete(ctx context.Context, id, kind string) (int64, error) {
	n, err := g.db.DeleteScopedEvent(ctx, id, kind)
	return n, eventError(err)
}

func (g EventGateway) Edit(ctx context.Context, id, kind, payload string) (int64, error) {
	n, err := g.db.EditScopedEvent(ctx, id, kind, payload)
	return n, eventError(err)
}
