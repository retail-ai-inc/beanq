package bmongo

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	mtest "github.com/retail-ai-inc/beanq/v4/internal/testutil/mongotest"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestPageBoundsRejectsUnboundedQueries(t *testing.T) {
	for _, pair := range [][2]int64{{0, 20}, {1, 0}, {1, 101}, {-1, 20}, {math.MaxInt64, 100}} {
		if _, _, err := PageBounds(pair[0], pair[1]); err == nil {
			t.Fatal(pair)
		}
	}
	if skip, limit, err := PageBounds(2, 20); err != nil || skip != 20 || limit != 20 {
		t.Fatalf("%d %d %v", skip, limit, err)
	}
}
func TestScopedEventCommandsEnforceResourceType(t *testing.T) {
	mt := mtest.New(t)
	for _, kind := range []string{bstatus.Logic, bstatus.Dlq} {
		mt.Run(kind, func(mt *mtest.T) {
			store := &BMongo{database: mt.DB, eventCollection: "events"}
			id := bson.NewObjectID()
			mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".events", mtest.FirstBatch))
			if _, err := store.ScopedEvent(context.Background(), id.Hex(), kind); !errors.Is(err, mongo.ErrNoDocuments) {
				mt.Fatal(err)
			}
			filter := mt.GetStartedEvent().Command.Lookup("filter").Document()
			if filter.Lookup("_id").ObjectID() != id || filter.Lookup("logType").StringValue() != kind {
				mt.Fatal(filter)
			}
			mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}})
			if _, err := store.DeleteScopedEvent(context.Background(), id.Hex(), kind); err != nil {
				mt.Fatal(err)
			}
			filter = mt.GetStartedEvent().Command.Lookup("deletes").Array().Index(0).Document().Lookup("q").Document()
			if filter.Lookup("logType").StringValue() != kind || filter.Lookup("uiRetry").Document().Lookup("$exists").Boolean() {
				mt.Fatal(filter)
			}
		})
	}
}
func TestRetryClaimIsAtomicAndScoped(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("claim", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, eventCollection: "events"}
		id := bson.NewObjectID()
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "value", Value: bson.D{{Key: "_id", Value: id}, {Key: "status", Value: bstatus.StatusFailed}}}})
		if _, err := store.ClaimEventRetry(context.Background(), id.Hex(), bstatus.Dlq, "token"); err != nil {
			mt.Fatal(err)
		}
		cmd := mt.GetStartedEvent().Command
		filter := cmd.Lookup("query").Document()
		if filter.Lookup("_id").ObjectID() != id || filter.Lookup("logType").StringValue() != bstatus.Dlq || filter.Lookup("status").StringValue() != bstatus.StatusFailed {
			mt.Fatal(filter)
		}
		if filter.Lookup("uiRetry").Document().Lookup("$exists").Boolean() {
			mt.Fatal(filter)
		}
		if !cmd.Lookup("new").Boolean() {
			mt.Fatal("claim must return the reserved record")
		}
	})
	mt.Run("invalid ID does not query", func(mt *mtest.T) {
		store := &BMongo{}
		if _, err := store.ScopedEvent(context.Background(), "bad", bstatus.Logic); !errors.Is(err, ErrInvalidEventID) {
			mt.Fatal(err)
		}
	})
}
func TestScopedEditCountsMatchedUnchangedRecord(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("same payload", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, eventCollection: "events"}
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 0}})
		count, err := store.EditScopedEvent(context.Background(), bson.NewObjectID().Hex(), bstatus.Logic, "same")
		if err != nil || count != 1 {
			mt.Fatalf("count=%d err=%v", count, err)
		}
		filter := mt.GetStartedEvent().Command.Lookup("updates").Array().Index(0).Document().Lookup("q").Document()
		if filter.Lookup("logType").StringValue() != bstatus.Logic {
			mt.Fatal(filter)
		}
	})
}

func TestRetryCompletionFencedByClaimToken(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("published DLQ cleanup", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, eventCollection: "events"}
		mt.AddMockResponses(
			bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}},
			bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}},
		)
		if err := store.CompleteEventRetry(context.Background(), bson.NewObjectID().Hex(), bstatus.Dlq, "owner"); err != nil {
			mt.Fatal(err)
		}
		filter := mt.GetStartedEvent().Command.Lookup("updates").Array().Index(0).Document().Lookup("q").Document()
		if filter.Lookup("uiRetry.token").StringValue() != "owner" || filter.Lookup("uiRetry.state").StringValue() != "claimed" {
			mt.Fatal(filter)
		}
		filter = mt.GetStartedEvent().Command.Lookup("deletes").Array().Index(0).Document().Lookup("q").Document()
		if filter.Lookup("uiRetry.token").StringValue() != "owner" || filter.Lookup("uiRetry.state").StringValue() != "published" || filter.Lookup("logType").StringValue() != bstatus.Dlq {
			mt.Fatal(filter)
		}
	})
	mt.Run("lost claim does not delete", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, eventCollection: "events"}
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 0}, {Key: "nModified", Value: 0}})
		if err := store.CompleteEventRetry(context.Background(), bson.NewObjectID().Hex(), bstatus.Dlq, "owner"); err == nil {
			mt.Fatal("expected lost claim error")
		}
		if len(mt.GetAllStartedEvents()) != 1 {
			mt.Fatal("lost claim must not trigger deletion")
		}
	})
}
