package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	access "github.com/retail-ai-inc/beanq/v4/internal/routers/app/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type Permission = identity.Permission
type Principal = identity.Principal

type accessMode uint8

const (
	AccessPublic accessMode = iota + 1
	AccessAccount
	AccessPermission
)

type AccessPolicy struct {
	Mode       accessMode
	Permission Permission
}

type PolicyKey struct{}
type PrincipalKey struct{}
type AuthorizationStore interface {
	access.Accounts
	AddOptLog(context.Context, map[string]any) error
}

type authorizationError struct {
	status  int
	message string
}

func (e *authorizationError) Error() string { return e.message }

func accessErrorStatus(err error) int {
	var failure *authorizationError
	if errors.As(err, &failure) {
		return failure.status
	}
	return http.StatusServiceUnavailable
}

func accessErrorCode(err error) string {
	switch accessErrorStatus(err) {
	case http.StatusUnauthorized:
		return berror.AuthExpireCode
	case http.StatusForbidden:
		return berror.UnauthorizedCode
	default:
		return berror.InternalServerErrorCode
	}
}

func authorizeRequest(r *http.Request, store AuthorizationStore, config ui.Ui, username string) (*Principal, error) {
	policy, ok := r.Context().Value(PolicyKey{}).(AccessPolicy)
	if !ok || (policy.Mode != AccessAccount && policy.Mode != AccessPermission) ||
		(policy.Mode == AccessPermission && !policy.Permission.Valid()) {
		return nil, &authorizationError{http.StatusForbidden, "route access policy is missing"}
	}
	var required *Permission
	if policy.Mode == AccessPermission {
		required = &policy.Permission
	}
	actor, err := access.Authorize(r.Context(), store, username, config.Root.UserName, required)
	if err == nil {
		return actor, nil
	}
	status := http.StatusServiceUnavailable
	switch {
	case errors.Is(err, access.ErrInactive):
		status = http.StatusUnauthorized
	case errors.Is(err, access.ErrForbidden), errors.Is(err, access.ErrMissingRole):
		status = http.StatusForbidden
	}
	return nil, &authorizationError{status, err.Error()}
}

func SessionInfo(w http.ResponseWriter, actor *Principal) {
	result, release := response.Get()
	defer release()
	permissions := actor.Permissions
	if permissions == nil {
		permissions = []int{}
	}
	result.Data = map[string]any{"account": actor.Username, "isRoot": actor.Root, "roles": permissions}
	_ = result.Json(w, http.StatusOK)
}
