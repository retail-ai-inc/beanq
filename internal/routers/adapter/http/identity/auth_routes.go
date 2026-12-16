package identity

import (
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
)

func AuthRoutes(login *Login) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Public("GET /ping", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("pong"))
		})
		router.Public("POST /api/v1/auth/login", login.Login)
		router.Public("POST /api/v1/auth/logout", login.Logout)
		router.Account("GET /api/v1/auth/me", router.SessionInfo)
		router.Public("GET /api/v1/auth/google", login.GoogleLogin)
		router.Public("GET /api/v1/auth/google/callback", login.GoogleCallBack)
		router.Public("GET /api/v1/auth/google/config", login.LoginAllowGoogle, middleware.RequireStorage(login.gateway != nil))
		// Compatibility endpoint used by UI clients released before the /api/v1 migration.
		router.Public("GET /login/allowGoogle", login.LoginAllowGoogle, middleware.RequireStorage(login.gateway != nil))
	}
}
