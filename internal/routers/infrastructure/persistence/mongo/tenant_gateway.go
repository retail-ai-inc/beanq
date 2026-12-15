package mongostore

import (
	"context"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type TenantGateway struct{ db *bmongo.BMongo }

func NewTenantGateway(db *bmongo.BMongo) identity.TenantGateway {
	if db == nil {
		return nil
	}
	return TenantGateway{db}
}

func encodeTenant(v identity.Tenant) bmongo.Tenants {
	return bmongo.Tenants{
		Id: v.Id, CreateAt: v.CreateAt, Code: v.Code, UpdateAt: v.UpdateAt,
		Mongo: bmongo.Mongo{Host: v.Mongo.Host, GCPHost: v.Mongo.GCPHost, Port: v.Mongo.Port, DbName: v.Mongo.DbName, DbUsername: v.Mongo.DbUsername, DbPassword: v.Mongo.DbPassword, SSL: bmongo.TenantSSL(v.Mongo.SSL)},
		Redis: bmongo.Redis{Host: v.Redis.Host, GCPHost: v.Redis.GCPHost, Port: v.Redis.Port, Password: v.Redis.Password, SSL: bmongo.TenantSSL(v.Redis.SSL)},
	}
}

func decodeTenant(v bmongo.Tenants) identity.Tenant {
	return identity.Tenant{
		Id: v.Id, CreateAt: v.CreateAt, Code: v.Code, UpdateAt: v.UpdateAt,
		Mongo: identity.Mongo{Host: v.Mongo.Host, GCPHost: v.Mongo.GCPHost, Port: v.Mongo.Port, DbName: v.Mongo.DbName, DbUsername: v.Mongo.DbUsername, DbPassword: v.Mongo.DbPassword, SSL: identity.TenantSSL(v.Mongo.SSL)},
		Redis: identity.Redis{Host: v.Redis.Host, GCPHost: v.Redis.GCPHost, Port: v.Redis.Port, Password: v.Redis.Password, SSL: identity.TenantSSL(v.Redis.SSL)},
	}
}

func (g TenantGateway) List(ctx context.Context, page, size int64) ([]identity.Tenant, int64, error) {
	rows, total, err := g.db.TenantsList(ctx, page, size)
	if rows == nil || err != nil {
		return nil, total, err
	}
	out := make([]identity.Tenant, len(rows))
	for i, v := range rows {
		out[i] = decodeTenant(v)
	}
	return out, total, nil
}

func (g TenantGateway) Get(ctx context.Context, id string) (*identity.Tenant, error) {
	row, err := g.db.TenantsInfo(ctx, id)
	if row == nil || err != nil {
		return nil, err
	}
	v := decodeTenant(*row)
	return &v, nil
}

func (g TenantGateway) Add(ctx context.Context, v identity.Tenant) (string, error) {
	row := encodeTenant(v)
	row.CreateAt = time.Now()
	return g.db.TenantsAdd(ctx, &row)
}

func (g TenantGateway) Edit(ctx context.Context, id string, v identity.Tenant) error {
	row := encodeTenant(v)
	return g.db.TenantsEdit(ctx, id, &row)
}

func (g TenantGateway) Delete(ctx context.Context, id string) error {
	return g.db.TenantsDelete(ctx, id)
}
