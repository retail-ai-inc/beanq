package bmongo

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestCheckPassword(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("valid credentials require active account but no role lookup", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch, bson.D{{Key: "_id", Value: "user-id"}}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err != nil || !valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
		command := mt.GetStartedEvent().Command
		filter := command.Lookup("filter").Document()
		if filter.Lookup("account").StringValue() != "user@example.com" ||
			filter.Lookup("password").StringValue() != "secret" ||
			filter.Lookup("active").Int32() != 1 {
			mt.Fatal(filter)
		}
		if mt.GetStartedEvent() != nil {
			mt.Fatal("password check performed additional queries")
		}
	})
	mt.Run("incorrect password or inactive account", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".managers", mtest.FirstBatch))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "wrong")
		if err != nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
	mt.Run("storage failure", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, managerCollection: "managers"}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}))
		valid, err := store.CheckPassword(context.Background(), "user@example.com", "secret")
		if err == nil || valid {
			mt.Fatalf("valid=%v err=%v", valid, err)
		}
	})
	if valid, err := (&BMongo{}).CheckPassword(context.Background(), "user@example.com", ""); valid || err != nil {
		t.Fatalf("empty password: valid=%v err=%v", valid, err)
	}
}
