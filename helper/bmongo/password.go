package bmongo

import (
	"context"
	"crypto/subtle"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// CheckPassword verifies current account credentials without requiring a role.
// An account-only password check must also work when its role has been deleted.
func (t *BMongo) CheckPassword(ctx context.Context, account, password string) (bool, error) {
	if !isValidEmail(account) || password == "" {
		return false, nil
	}
	filter := bson.D{
		{Key: "account", Value: bson.D{{Key: "$eq", Value: account}}},
		{Key: "active", Value: 1},
	}
	var credential struct {
		Password string `bson:"password"`
	}
	err := t.database.Collection(t.managerCollection).FindOne(ctx, filter,
		options.FindOne().SetProjection(bson.M{"password": 1, "_id": 0}),
	).Decode(&credential)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if credential.Password == "" {
		return false, nil
	}
	// Equal-length passwords are compared in constant time; differing lengths fail immediately.
	return subtle.ConstantTimeCompare([]byte(credential.Password), []byte(password)) == 1, nil
}
