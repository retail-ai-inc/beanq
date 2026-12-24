package bmongo

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ValidatePassword(password string) error {
	if len(password) < 12 || len(password) > 72 {
		return errors.New("password must contain between 12 and 72 bytes")
	}
	return nil
}

func ValidateNewUser(account, password, kind string) error {
	if !isValidEmail(account) {
		return errors.New("account must be an email address")
	}
	if kind != "" && kind != "normal" && kind != "google" {
		return errors.New("invalid account type")
	}
	if kind == "google" {
		return nil
	}
	return ValidatePassword(password)
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func passwordMatches(hash, password string) bool {
	return hash != "" && password != "" && len(password) <= 72 && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// CheckPassword verifies current credentials without requiring an existing role.
// Only local accounts can use a password; Google accounts must use their provider.
func (t *BMongo) CheckPassword(ctx context.Context, account, password string) (bool, error) {
	if !isValidEmail(account) || password == "" || len(password) > 72 {
		return false, nil
	}
	filter := bson.D{
		{Key: "account", Value: bson.D{{Key: "$eq", Value: account}}},
		{Key: "active", Value: 1},
		{Key: "type", Value: "normal"},
	}
	var credential struct {
		PasswordHash string `bson:"passwordHash"`
	}
	err := t.database.Collection(t.managerCollection).FindOne(ctx, filter,
		options.FindOne().SetProjection(bson.M{"passwordHash": 1, "_id": 0}),
	).Decode(&credential)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return passwordMatches(credential.PasswordHash, password), nil
}

// MigrateCredentials removes legacy plaintext credentials before the UI starts.
// Compare-and-set updates make simultaneous starts and password resets safe.
func (t *BMongo) MigrateCredentials(ctx context.Context) error {
	collection := t.database.Collection(t.managerCollection)
	cursor, err := collection.Find(ctx, bson.M{"$or": bson.A{
		bson.M{"password": bson.M{"$ne": "", "$exists": true}},
		bson.M{"credentialVersion": bson.M{"$in": bson.A{nil, ""}}},
	}}, options.Find().SetProjection(bson.M{"password": 1, "passwordHash": 1, "credentialVersion": 1}))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var old struct {
			ID       bson.ObjectID `bson:"_id"`
			Password string        `bson:"password"`
			Hash     string        `bson:"passwordHash"`
			Version  string        `bson:"credentialVersion"`
		}
		if err := cursor.Decode(&old); err != nil {
			return err
		}
		hash := old.Hash
		if old.Password != "" && hash == "" {
			// Legacy passwords can exceed bcrypt's input limit. Require a reset
			// rather than silently truncate, while still removing the plaintext.
			if len(old.Password) <= 72 {
				hash, err = hashPassword(old.Password)
				if err != nil {
					return fmt.Errorf("migrate account credential: %w", err)
				}
			}
		}
		filter := bson.M{"_id": old.ID, "password": old.Password}
		if old.Password == "" {
			filter["password"] = bson.M{"$in": bson.A{nil, ""}}
		}
		if old.Version == "" {
			filter["credentialVersion"] = bson.M{"$in": bson.A{nil, ""}}
		} else {
			filter["credentialVersion"] = old.Version
		}
		_, err = collection.UpdateOne(ctx, filter, bson.M{"$set": bson.M{
			"password": "", "passwordHash": hash, "credentialVersion": rand.Text(),
		}})
		if err != nil {
			return err
		}
	}
	return cursor.Err()
}

func (t *BMongo) EnsureAccountIndex(ctx context.Context) error {
	_, err := t.database.Collection(t.managerCollection).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "account", Value: 1}}, Options: options.Index().SetUnique(true).SetName("account_unique"),
	})
	return err
}
