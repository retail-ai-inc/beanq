package router

import (
	"context"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

type Router struct {
	Sessions tokens.Backend
	Mux      *http.ServeMux
	Store    middleware.AuthorizationStore
	Config   ui.Ui
	Security security.HTTP
	Policies map[string]middleware.AccessPolicy
}

func NewRouter() *Router {
	var cfg security.HTTP
	cfg.ApplyDefaults()
	return &Router{Sessions: tokens.NewMemoryBackend(), Security: cfg, Mux: http.NewServeMux(), Policies: make(map[string]middleware.AccessPolicy)}
}

// Unclassified routes are configuration errors, including routes accessed by root.
func (r *Router) HandleFunc(pattern string, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	panic("route requires an explicit access policy: " + pattern)
}

func (r *Router) Public(pattern string, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	r.register(pattern, middleware.AccessPolicy{Mode: middleware.AccessPublic}, handler, middles...)
}

func (r *Router) Account(pattern string, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	r.register(pattern, middleware.AccessPolicy{Mode: middleware.AccessAccount}, handler, append([]middleware.Middleware{middleware.Auth(r.Store, r.Config, r.Security.Cookie.Name, r.Sessions)}, middles...)...)
}

func (r *Router) Protected(pattern string, permission middleware.Permission, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	r.register(pattern, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: permission}, handler, append([]middleware.Middleware{middleware.Auth(r.Store, r.Config, r.Security.Cookie.Name, r.Sessions)}, middles...)...)
}

func (r *Router) Stream(pattern string, permission middleware.Permission, event string, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	r.register(pattern, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: permission}, handler, append([]middleware.Middleware{middleware.AuthSSE(r.Store, r.Config, event, r.Security.Cookie.Name, r.Sessions)}, middles...)...)
}

func (r *Router) register(pattern string, policy middleware.AccessPolicy, handler middleware.HandleFunc, middles ...middleware.Middleware) {
	if policy.Mode != middleware.AccessPublic && policy.Mode != middleware.AccessAccount && policy.Mode != middleware.AccessPermission {
		panic("invalid access policy: " + pattern)
	}
	if policy.Mode == middleware.AccessPermission && !policy.Permission.Valid() {
		panic("invalid route permission: " + pattern)
	}
	for i := len(middles) - 1; i >= 0; i-- {
		handler = middles[i](handler)
	}
	handler = middleware.HeaderRule(r.Security.Header)(middleware.Recover()(handler))
	r.Policies[pattern] = policy
	r.Mux.HandleFunc(pattern, func(w http.ResponseWriter, request *http.Request) {
		ctx := context.WithValue(request.Context(), middleware.PolicyKey{}, policy)
		handler(w, request.WithContext(ctx))
	})
}
