package mongostore

import (
	"context"
	"regexp"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserGateway struct{ db *bmongo.BMongo }

func NewUserGateway(db *bmongo.BMongo) identity.UserGateway {
	if db == nil {
		return nil
	}
	return UserGateway{db}
}

func accountFilter(account string) bson.M {
	filter := bson.M{}
	if account != "" {
		filter["account"] = bson.M{"$regex": regexp.QuoteMeta(account), "$options": "i"}
	}
	return filter
}

func documents(rows []bson.M) []map[string]any {
	if rows == nil {
		return nil
	}
	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		out[i] = row
	}
	return out
}

func (g UserGateway) List(ctx context.Context, account string, page, size int64) ([]map[string]any, int64, error) {
	rows, total, err := g.db.UserLogs(ctx, accountFilter(account), page, size)
	return documents(rows), total, err
}

func (g UserGateway) Add(ctx context.Context, u identity.CreateUser) error {
	return g.db.AddUser(ctx, &bmongo.User{GoogleID: u.GoogleID, Account: u.Account, Password: u.Password, Type: u.Type, Active: u.Active, Detail: u.Detail, RoleId: u.RoleID})
}

func (g UserGateway) Edit(ctx context.Context, id string, u identity.EditUser) (int64, error) {
	return g.db.EditUser(ctx, id, map[string]any{"googleId": u.GoogleID, "password": u.Password, "active": u.Active, "type": u.Type, "detail": u.Detail, "roleId": u.RoleID})
}

func (g UserGateway) Delete(ctx context.Context, id string) (int64, error) {
	return g.db.DeleteUser(ctx, id)
}

func (g UserGateway) CheckPassword(ctx context.Context, name, pwd string) (bool, error) {
	return g.db.CheckPassword(ctx, name, pwd)
}
