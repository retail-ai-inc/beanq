package bootstrap

import (
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	"go.uber.org/fx"
)

type groups struct {
	fx.In
	Routes []routing.RouteGroup `group:"routes"`
}

func assemble(d Dependencies, g groups, store middleware.AuthorizationStore, sessions tokens.Backend) *routing.Router {
	r := routing.NewRouter()
	r.Store = store
	r.Sessions = sessions
	r.Config = d.UI
	r.Security = d.Security
	r.RegisterStatic(d.Assets, d.Modified)
	for _, register := range g.Routes {
		register(r)
	}
	return r
}

func Module(d Dependencies) fx.Option {
	d.Security.ApplyDefaults()
	return fx.Options(fx.Supply(d), modules)
}
