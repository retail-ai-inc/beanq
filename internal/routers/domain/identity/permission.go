package identity

import "slices"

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

func (p Permission) Valid() bool {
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

type Principal struct {
	AccountID         string
	CredentialVersion string
	Username          string
	RoleID            string
	Root              bool
	Permissions       []int
}

func (p Principal) Allows(required Permission) bool {
	return required.Valid() && (p.Root || slices.Contains(p.Permissions, int(required)))
}
