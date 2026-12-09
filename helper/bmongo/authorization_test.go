package bmongo

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestActiveAccountAuthorizationProjection(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("only active account metadata", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch,
			bson.D{{Key: "account", Value: "user@example.com"}, {Key: "active", Value: int32(1)}, {Key: "roleId", Value: "role"}}))
		user, err := store.ActiveAccount(context.Background(), "user@example.com")
		if err != nil || user.Active != 1 || user.RoleId != "role" {
			mt.Fatalf("user=%+v err=%v", user, err)
		}
		command := mt.GetStartedEvent().Command
		filter := command.Lookup("filter").Document()
		if filter.Lookup("account").StringValue() != "user@example.com" || filter.Lookup("active").Int32() != 1 {
			mt.Fatal(filter)
		}
		projection := command.Lookup("projection").Document()
		if projection.Lookup("account").Int32() != 1 || projection.Lookup("active").Int32() != 1 || projection.Lookup("roleId").Int32() != 1 {
			mt.Fatal(projection)
		}
		if _, err := projection.LookupErr("password"); err == nil {
			mt.Fatal("authorization requested credentials")
		}
	})
	mt.Run("inactive or deleted account", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch))
		if _, err := store.ActiveAccount(context.Background(), "user@example.com"); !errors.Is(err, ErrInactiveAccount) {
			mt.Fatal(err)
		}
	})
	mt.Run("storage errors are not mistaken for missing accounts", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}))
		if _, err := store.ActiveAccount(context.Background(), "user@example.com"); err == nil || errors.Is(err, ErrInactiveAccount) {
			mt.Fatal(err)
		}
	})
}

func TestRolePermissionsAuthorizationLookup(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("permissions", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, roleCollection: "roles"}
		id := primitive.NewObjectID()
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".roles", mtest.FirstBatch,
			bson.D{{Key: "_id", Value: id}, {Key: "roles", Value: bson.A{int32(39)}}}))
		permissions, err := store.RolePermissions(context.Background(), id.Hex())
		if err != nil || len(permissions) != 1 || permissions[0] != 39 {
			mt.Fatalf("permissions=%v err=%v", permissions, err)
		}
		command := mt.GetStartedEvent().Command
		if command.Lookup("filter").Document().Lookup("_id").ObjectID() != id {
			mt.Fatal(command)
		}
	})
	mt.Run("deleted role", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, roleCollection: "roles"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".roles", mtest.FirstBatch))
		if _, err := store.RolePermissions(context.Background(), primitive.NewObjectID().Hex()); !errors.Is(err, ErrRoleUnavailable) {
			mt.Fatal(err)
		}
	})
	mt.Run("invalid role does not query database", func(mt *mtest.T) {
		store := &BMongo{}
		if _, err := store.RolePermissions(context.Background(), "invalid"); !errors.Is(err, ErrRoleUnavailable) {
			mt.Fatal(err)
		}
	})
}
