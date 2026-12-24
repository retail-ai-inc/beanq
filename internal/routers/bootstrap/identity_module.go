package bootstrap

import (
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"go.uber.org/fx"
)

var identityModule = fx.Options(
	fx.Provide(func(d Dependencies) tokens.Backend {
		if d.Redis == nil {
			return tokens.NewMemoryBackend()
		}
		return tokens.NewRedisBackend(d.Redis, d.Prefix)
	}),
	fx.Provide(func(d Dependencies, b tokens.Backend) *tokens.Manager { return tokens.NewManager(d.UI, b) }),
	fx.Provide(func(d Dependencies) middleware.AuthorizationStore {
		if d.History == nil {
			return nil
		}
		return mongostore.Accounts{AccountStore: d.History}
	}),
	module("administration", identityhttp.AdministrationRoutes,
		mongostore.NewUserGateway, mongostore.NewRoleGateway, mongostore.NewTenantGateway,
		func(g domain.UserGateway, cfg ui.Ui, manager *tokens.Manager) *identityhttp.User {
			return identityhttp.NewUser(g, cfg, manager)
		}, identityhttp.NewRole, identityhttp.NewTenants),
	module("auth", identityhttp.AuthRoutes, mongostore.NewLoginGateway, identityhttp.NewLogin),
)
