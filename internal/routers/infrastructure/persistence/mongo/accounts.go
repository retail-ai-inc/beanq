package mongostore

import (
	"context"
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/identity"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type AccountStore interface {
	AddOptLog(context.Context, map[string]any) error
	ActiveAccount(context.Context, string) (*bmongo.User, error)
	RolePermissions(context.Context, string) ([]int, error)
}

type Accounts struct{ AccountStore }

func (s Accounts) Account(ctx context.Context, username string) (*domain.Principal, error) {
	user, err := s.ActiveAccount(ctx, username)
	if errors.Is(err, bmongo.ErrInactiveAccount) || (err == nil && (user == nil || user.Active != 1)) {
		return nil, identity.ErrInactive
	}
	if err != nil {
		return nil, err
	}
	return &domain.Principal{AccountID: user.ID.Hex(), RoleID: user.RoleId, CredentialVersion: user.CredentialVersion}, nil
}

func (s Accounts) Permissions(ctx context.Context, role string) ([]int, error) {
	ids, err := s.RolePermissions(ctx, role)
	if errors.Is(err, bmongo.ErrRoleUnavailable) {
		return nil, identity.ErrMissingRole
	}
	return ids, err
}
