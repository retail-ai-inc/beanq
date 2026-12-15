package bootstrap

import (
	"context"

	eventhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	pub "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/publisher"
	"go.uber.org/fx"
)

var eventModule = fx.Options(
	module("events", eventhttp.EventsRoutes,
		mongostore.NewEventGateway, event.New,
		func(d Dependencies) domain.RetryGateway {
			if d.History == nil {
				return nil
			}
			return mongostore.Retries{RetryStore: d.History}
		},
		pub.NewFactory, retryPublisher, event.NewRetry, eventhttp.NewEventLog, eventhttp.NewDlq,
	),
)

func retryPublisher(factory pub.Factory) event.Publish {
	return func(ctx context.Context, data map[string]any) error { return pub.Publish(ctx, data, factory) }
}
