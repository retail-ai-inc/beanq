package bmongo

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CheckPassword verifies current account credentials without requiring a role.
// An account-only password check must also work when its role has been deleted.
func (t *BMongo) CheckPassword(ctx context.Context, account, password string) (bool, error) {
	if account == "" || password == "" {
		return false, nil
	}
	err := t.database.Collection(t.managerCollection).FindOne(ctx, bson.M{
		"account": account, "password": password, "active": 1,
	}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err
}
