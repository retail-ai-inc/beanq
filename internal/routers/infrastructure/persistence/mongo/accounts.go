package mongostore

import (
	"context"
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/identity"
)

type AccountStore interface {
	AddOptLog(context.Context, map[string]any) error
	ActiveAccount(context.Context, string) (*bmongo.User, error)
	RolePermissions(context.Context, string) ([]int, error)
}

type Accounts struct{ AccountStore }

func (s Accounts) RoleID(ctx context.Context, username string) (string, error) {
	user, err := s.ActiveAccount(ctx, username)
	if errors.Is(err, bmongo.ErrInactiveAccount) || (err == nil && (user == nil || user.Active != 1)) {
		return "", identity.ErrInactive
	}
	if err != nil {
		return "", err
	}
	return user.RoleId, nil
}

func (s Accounts) Permissions(ctx context.Context, role string) ([]int, error) {
	ids, err := s.RolePermissions(ctx, role)
	if errors.Is(err, bmongo.ErrRoleUnavailable) {
		return nil, identity.ErrMissingRole
	}
	return ids, err
}
