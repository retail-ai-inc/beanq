package bmongo

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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
	// Hash only to obtain fixed-length inputs for constant-time comparison.
	// This preserves the existing storage format; it is not password hashing for storage.
	stored := sha256.Sum256([]byte(credential.Password))
	supplied := sha256.Sum256([]byte(password))
	return subtle.ConstantTimeCompare(stored[:], supplied[:]) == 1, nil
}
