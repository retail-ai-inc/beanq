package mongostore

import (
	"context"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/workflow"
	mtest "github.com/retail-ai-inc/beanq/v4/internal/testutil/mongotest"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestWorkflowStoreUsesBoundedPaginationAndCount(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("paged records", func(mt *mtest.T) {
		store := Workflows{Collection: mt.DB.Collection("workflows")}
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, mt.DB.Name()+".workflows", mtest.FirstBatch, bson.D{{Key: "name", Value: "workflow"}}),
			mtest.CreateCursorResponse(0, mt.DB.Name()+".workflows", mtest.FirstBatch, bson.D{{Key: "n", Value: int64(21)}}),
		)
		data, total, err := store.List(context.Background(), workflow.Query{Status: "failed", Page: 2, PageSize: 10})
		if err != nil || len(data) != 1 || total != 21 {
			mt.Fatalf("data=%v total=%d err=%v", data, total, err)
		}
		cmd := mt.GetStartedEvent().Command
		if cmd.Lookup("skip").Int64() != 10 || cmd.Lookup("limit").Int64() != 10 || cmd.Lookup("filter").Document().Lookup("Status").StringValue() != "failed" {
			mt.Fatal(cmd)
		}
	})
	mt.Run("invalid pagination avoids database", func(mt *mtest.T) {
		store := Workflows{Collection: mt.DB.Collection("workflows")}
		if _, _, err := store.List(context.Background(), workflow.Query{Page: 1, PageSize: 0}); err == nil {
			mt.Fatal("unlimited query accepted")
		}
		if len(mt.GetAllStartedEvents()) != 0 {
			mt.Fatal("invalid query reached database")
		}
	})
}
