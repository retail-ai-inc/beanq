package bootstrap

import (
	queuehttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/queue"
	queueapp "github.com/retail-ai-inc/beanq/v4/internal/routers/app/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/queue"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
	"go.uber.org/fx"
)

var queueModule = fx.Options(
	module("queues", queuehttp.QueuesRoutes, fx.Annotate(redisstore.NewQueues, fx.As(new(queue.Gateway))), queueapp.New, queuehttp.NewQueue),
)
