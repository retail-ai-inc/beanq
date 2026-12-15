package router

import (
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/identity"
)

func (r *Router) SessionInfo(w http.ResponseWriter, request *http.Request) {
	actor := request.Context().Value(middleware.PrincipalKey{}).(*middleware.Principal)
	// Account-only routes intentionally do not require a valid role. Missing roles
	// produce an empty UI permission list, while storage errors remain fail-closed.
	if !actor.Root {
		permissions, err := r.Store.Permissions(request.Context(), actor.RoleID)
		if err != nil && !errors.Is(err, identity.ErrMissingRole) {
			reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "unable to verify permissions")
			return
		}
		actor.Permissions = permissions
	}
	middleware.SessionInfo(w, actor)
}
