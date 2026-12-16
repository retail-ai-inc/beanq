package bootstrap

import (
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"go.uber.org/fx"
)

var identityModule = fx.Options(
	fx.Provide(func(d Dependencies) middleware.AuthorizationStore {
		if d.History == nil {
			return nil
		}
		return mongostore.Accounts{AccountStore: d.History}
	}),
	module("administration", identityhttp.AdministrationRoutes,
		mongostore.NewUserGateway, mongostore.NewRoleGateway, mongostore.NewTenantGateway,
		identityhttp.NewUser, identityhttp.NewRole, identityhttp.NewTenants),
	module("auth", identityhttp.AuthRoutes, mongostore.NewLoginGateway, identityhttp.NewLogin),
)
