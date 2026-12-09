package routers

import (
	"context"
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
)

// Existing persisted permission IDs must never be renumbered.
type Permission int

const (
	PermissionHome            Permission = 1
	PermissionSchedule        Permission = 2
	PermissionQueue           Permission = 3
	PermissionEventRead       Permission = 5
	PermissionEventEdit       Permission = 6
	PermissionEventDelete     Permission = 7
	PermissionEventRetry      Permission = 8
	PermissionDLQRead         Permission = 9
	PermissionDLQDelete       Permission = 11
	PermissionDLQRetry        Permission = 12
	PermissionWorkflowRead    Permission = 13
	PermissionWorkflowDelete  Permission = 15
	PermissionRedisInfo       Permission = 18
	PermissionRedisMonitor    Permission = 19
	PermissionOperationRead   Permission = 21
	PermissionUserRead        Permission = 22
	PermissionUserAdd         Permission = 23
	PermissionUserDelete      Permission = 24
	PermissionUserEdit        Permission = 25
	PermissionRoleRead        Permission = 26
	PermissionRoleAdd         Permission = 27
	PermissionRoleDelete      Permission = 28
	PermissionRoleEdit        Permission = 29
	PermissionOperationDelete Permission = 30
	PermissionConfig          Permission = 31
	PermissionTenantRead      Permission = 34
	PermissionMongoInfo       Permission = 35
	PermissionTenantAdd       Permission = 36
	PermissionTenantEdit      Permission = 37
	PermissionTenantDelete    Permission = 38
	PermissionRedisKeyRead    Permission = 39
	PermissionRedisKeyDelete  Permission = 40
	PermissionRedisLogRead    Permission = 41
	PermissionRedisLogDelete  Permission = 42
	PermissionRedisLogRetry   Permission = 43
)

func validPermission(p Permission) bool {
	switch p {
	case PermissionHome, PermissionSchedule, PermissionQueue,
		PermissionEventRead, PermissionEventEdit, PermissionEventDelete, PermissionEventRetry,
		PermissionDLQRead, PermissionDLQDelete, PermissionDLQRetry, PermissionWorkflowRead, PermissionWorkflowDelete,
		PermissionRedisInfo, PermissionRedisMonitor, PermissionOperationRead, PermissionUserRead, PermissionUserAdd,
		PermissionUserDelete, PermissionUserEdit, PermissionRoleRead, PermissionRoleAdd, PermissionRoleDelete,
		PermissionRoleEdit, PermissionOperationDelete, PermissionConfig, PermissionTenantRead, PermissionMongoInfo,
		PermissionTenantAdd, PermissionTenantEdit, PermissionTenantDelete, PermissionRedisKeyRead,
		PermissionRedisKeyDelete, PermissionRedisLogRead, PermissionRedisLogDelete, PermissionRedisLogRetry:
		return true
	}
	return false
}

type accessMode uint8

const (
	accessPublic accessMode = iota + 1
	accessAccount
	accessPermission
)

type accessPolicy struct {
	mode       accessMode
	permission Permission
}
type policyKey struct{}
type principalKey struct{}
type principal struct {
	Username    string
	RoleID      string
	Root        bool
	Permissions []int
}
type authorizationStore interface {
	ActiveAccount(context.Context, string) (*bmongo.User, error)
	RolePermissions(context.Context, string) ([]int, error)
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

func authorizeRequest(r *http.Request, store authorizationStore, config ui.Ui, username string) (*principal, error) {
	policy, ok := r.Context().Value(policyKey{}).(accessPolicy)
	if !ok || (policy.mode != accessAccount && policy.mode != accessPermission) ||
		(policy.mode == accessPermission && !validPermission(policy.permission)) {
		return nil, &authorizationError{http.StatusForbidden, "route access policy is missing"}
	}
	// Even root cannot bypass an undeclared route policy.
	if config.Root.UserName != "" && username == config.Root.UserName {
		return &principal{Username: username, Root: true, Permissions: []int{}}, nil
	}
	if store == nil {
		return nil, &authorizationError{http.StatusServiceUnavailable, "authorization storage is unavailable"}
	}
	user, err := store.ActiveAccount(r.Context(), username)
	if errors.Is(err, bmongo.ErrInactiveAccount) || (err == nil && (user == nil || user.Active != 1)) {
		return nil, &authorizationError{http.StatusUnauthorized, "account is disabled or does not exist"}
	}
	if err != nil {
		return nil, &authorizationError{http.StatusServiceUnavailable, "unable to verify account"}
	}
	actor := &principal{Username: username, RoleID: user.RoleId, Permissions: []int{}}
	if policy.mode == accessAccount {
		return actor, nil
	}
	actor.Permissions, err = store.RolePermissions(r.Context(), user.RoleId)
	if errors.Is(err, bmongo.ErrRoleUnavailable) {
		return nil, &authorizationError{http.StatusForbidden, "role is missing or invalid"}
	}
	if err != nil {
		return nil, &authorizationError{http.StatusServiceUnavailable, "unable to verify permissions"}
	}
	for _, permission := range actor.Permissions {
		if Permission(permission) == policy.permission {
			return actor, nil
		}
	}
	return nil, &authorizationError{http.StatusForbidden, "no permission"}
}

func (r *Router) sessionInfo(w http.ResponseWriter, request *http.Request) {
	actor := request.Context().Value(principalKey{}).(*principal)
	// Account-only routes intentionally do not require a valid role. Missing roles
	// produce an empty UI permission list, while storage errors remain fail-closed.
	if !actor.Root {
		permissions, err := r.store.RolePermissions(request.Context(), actor.RoleID)
		if err != nil && !errors.Is(err, bmongo.ErrRoleUnavailable) {
			writeAPIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "unable to verify permissions")
			return
		}
		actor.Permissions = permissions
	}
	writeSessionInfo(w, actor)
}

func writeSessionInfo(w http.ResponseWriter, actor *principal) {
	result, release := response.Get()
	defer release()
	permissions := actor.Permissions
	if permissions == nil {
		permissions = []int{}
	}
	result.Data = map[string]any{"account": actor.Username, "isRoot": actor.Root, "roles": permissions}
	_ = result.Json(w, http.StatusOK)
}
