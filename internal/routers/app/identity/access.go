package identity

import (
	"context"
	"errors"

	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type Accounts interface {
	Account(context.Context, string) (*domain.Principal, error)
	Permissions(context.Context, string) ([]int, error)
}

var (
	ErrInactive    = errors.New("account is disabled or does not exist")
	ErrMissingRole = errors.New("role is missing or invalid")
	ErrForbidden   = errors.New("no permission")
	ErrStorage     = errors.New("authorization storage is unavailable")
	ErrAccount     = errors.New("unable to verify account")
	ErrPermissions = errors.New("unable to verify permissions")
)

// A nil permission denotes an authenticated account route.
func Authorize(ctx context.Context, store Accounts, username, root string, required *domain.Permission) (*domain.Principal, error) {
	if required != nil && !required.Valid() {
		return nil, ErrForbidden
	}
	actor := &domain.Principal{Username: username, Permissions: []int{}}
	if root != "" && username == root {
		actor.Root = true
		return actor, nil
	}
	if store == nil {
		return nil, ErrStorage
	}
	account, err := store.Account(ctx, username)
	if errors.Is(err, ErrInactive) {
		return nil, ErrInactive
	}
	if err != nil {
		return nil, ErrAccount
	}
	actor.RoleID = account.RoleID
	actor.AccountID = account.AccountID
	actor.CredentialVersion = account.CredentialVersion
	if required == nil {
		return actor, nil
	}
	actor.Permissions, err = store.Permissions(ctx, actor.RoleID)
	if errors.Is(err, ErrMissingRole) {
		return nil, ErrMissingRole
	}
	if err != nil {
		return nil, ErrPermissions
	}
	if !actor.Allows(*required) {
		return nil, ErrForbidden
	}
	return actor, nil
}
