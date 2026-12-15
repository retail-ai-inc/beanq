package mongostore

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type RoleGateway struct{ db *bmongo.BMongo }

func NewRoleGateway(db *bmongo.BMongo) identity.RoleGateway {
	if db == nil {
		return nil
	}
	return RoleGateway{db}
}

func (g RoleGateway) List(ctx context.Context, page, size int64) ([]map[string]any, int64, error) {
	rows, total, err := g.db.Roles(ctx, nil, page, size)
	return documents(rows), total, err
}

func (g RoleGateway) Add(ctx context.Context, r identity.CreateRole) error {
	return g.db.AddRole(ctx, &bmongo.Role{Name: r.Name, Roles: r.Roles})
}

func (g RoleGateway) Edit(ctx context.Context, id string, r identity.EditRole) (int64, error) {
	return g.db.EditRole(ctx, id, map[string]any{"roles": r.Roles, "detail": r.Detail})
}

func (g RoleGateway) Delete(ctx context.Context, id string) (int64, error) {
	return g.db.DeleteRole(ctx, id)
}
