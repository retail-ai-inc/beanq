package mongostore

import (
	"context"
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/client/identity"
)

type loginGateway struct{ *bmongo.BMongo }

func NewLoginGateway(db *bmongo.BMongo) identity.LoginGateway {
	if db == nil {
		return nil
	}
	return loginGateway{db}
}

var errAccountMissing = errors.New("account not found")

func (g loginGateway) CheckUser(ctx context.Context, name, password string) ([]int, error) {
	u, err := g.BMongo.CheckUser(ctx, name, password)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errAccountMissing
	}
	return u.Roles, nil
}

func (g loginGateway) CheckGoogleUser(ctx context.Context, email string) error {
	u, err := g.BMongo.CheckGoogleUser(ctx, email)
	if err != nil {
		return err
	}
	if u == nil {
		return errAccountMissing
	}
	return nil
}
