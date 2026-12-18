package bootstrap

import (
	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	adminhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/administration"
	dashhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/dashboard"
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	monitorhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/monitoring"
	workflowhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/workflow"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/workflow"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
	"go.uber.org/fx"
)

var modules = fx.Options(
	fx.Provide(
		assemble,
		func(d Dependencies) dashhttp.History {
			if d.History == nil {
				return nil
			}
			return d.History
		},
		func(d Dependencies) adminhttp.ConfigGateway {
			if d.History == nil {
				return nil
			}
			return d.History
		},
		func(d Dependencies) adminhttp.MongoGateway {
			if d.History == nil {
				return nil
			}
			return mongostore.Monitoring{DB: d.History}
		},
		func(d Dependencies) monitorhttp.HistoryGateway {
			if d.History == nil {
				return nil
			}
			return mongostore.Monitoring{DB: d.History}
		},
		fx.Annotate(redisstore.NewOperations,
			fx.As(new(adminhttp.ClientReader)),
			fx.As(new(dashhttp.PodReader)), fx.As(new(dashhttp.Gateway)),
			fx.As(new(adminhttp.RedisGateway)), fx.As(new(identityhttp.NodeReader)),
		),
		func(d Dependencies) redis.UniversalClient { return d.Redis },
		func(d Dependencies) *bmongo.BMongo { return d.History },

		func(d Dependencies) string { return d.Prefix },
		func(d Dependencies) ui.Ui { return d.UI },
		func(d Dependencies) security.Cookie { return d.Security.Cookie },
	),
	identityModule,
	module("dashboard", dashhttp.DashboardRoutes, dashhttp.NewDashboard, dashhttp.NewPod),
	module("workflow", workflowhttp.WorkflowRoutes,
		func(d Dependencies) workflow.Store {
			if d.Workflow == nil {
				return nil
			}
			return mongostore.Workflows{Collection: d.Workflow}
		}, workflowhttp.NewWorkFlow,
	),
	eventModule,
	module("infrastructure", adminhttp.InfrastructureRoutes, adminhttp.NewRedisInfo, adminhttp.NewClient, adminhttp.NewMongoInfo),
	module("logs", monitorhttp.LogsRoutes, fx.Annotate(redisstore.NewLogs, fx.As(new(monitorhttp.LogStore))), monitorhttp.NewLog),
	queueModule,
)

func module(name string, routes any, providers ...any) fx.Option {
	return fx.Module(name,
		fx.Provide(providers...),
		fx.Provide(fx.Annotate(routes, fx.ResultTags(`group:"routes"`))),
	)
}
