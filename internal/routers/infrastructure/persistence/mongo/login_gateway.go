package mongostore

import (
	"context"
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/client/identity"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type loginGateway struct{ *bmongo.BMongo }

func NewLoginGateway(db *bmongo.BMongo) identity.LoginGateway {
	if db == nil {
		return nil
	}
	return loginGateway{db}
}

var errAccountMissing = errors.New("account not found")

func (g loginGateway) CheckUser(ctx context.Context, name, password string) (*domain.Principal, error) {
	u, err := g.BMongo.CheckUser(ctx, name, password)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errAccountMissing
	}
	return loginPrincipal(u), nil
}

func (g loginGateway) CheckGoogleUser(ctx context.Context, email, providerID string) (*domain.Principal, error) {
	u, err := g.BMongo.CheckGoogleUser(ctx, email, providerID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errAccountMissing
	}
	return loginPrincipal(u), nil
}

func loginPrincipal(u *bmongo.User) *domain.Principal {
	return &domain.Principal{Username: u.Account, AccountID: u.ID.Hex(), RoleID: u.RoleId, CredentialVersion: u.CredentialVersion, Permissions: u.Roles}
}
