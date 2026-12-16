package queue

import (
	"context"
	"testing"

	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
)

type queryStub struct {
	queue.Gateway
	route queue.Route
	limit int
}

func (s *queryStub) Messages(_ context.Context, r queue.Route, limit int) ([]queue.Message, error) {
	s.route = r
	s.limit = limit
	return nil, nil
}

func TestDetailBounds(t *testing.T) {
	store := new(queryStub)
	svc := New(store)
	if _, err := svc.Detail(context.Background(), api.DetailQuery{ID: "bad"}); err != nil || store.limit != 0 {
		t.Fatal("unexpected query")
	}
	if _, err := svc.Detail(context.Background(), api.DetailQuery{ID: "shop:order:created"}); err != nil || store.limit != 50 || store.route.Channel != "shop" || store.route.Topic != "order:created" {
		t.Fatalf("query: %+v", store)
	}
}
