package bmongo

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestConfiguredCollectionNames(t *testing.T) {
	tests := []struct {
		name       string
		configured map[string]string
		want       []string
	}{
		{name: "nil", want: []string{}},
		{name: "empty", configured: map[string]string{}, want: []string{}},
		{name: "physical names and custom keys", configured: map[string]string{"event": "custom_events", "other": "custom_audit", "empty": "", "alias": "custom_events"}, want: []string{"custom_audit", "custom_events"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := configuredCollectionNames(tt.configured); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("configuredCollectionNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMongoDetailEmptyAllowlist(t *testing.T) {
	// A nil database proves an empty configuration issues no database commands.
	store := &BMongo{}
	got, err := store.MongoDetail(context.Background())
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("MongoDetail() = %v, %v; want non-nil empty slice", got, err)
	}
}

func TestMongoDetailConfiguredCollections(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("only request configured physical names", func(mt *mtest.T) {
		configured := map[string]string{"event": "custom_events", "manager": "custom_managers", "alias": "custom_events", "empty": ""}
		store := &BMongo{database: mt.DB, detailCollections: configuredCollectionNames(configured)}
		// Later changes to the caller's map must not broaden the stored allowlist.
		configured["unrelated"] = "private_data"
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, mt.DB.Name()+".$cmd.listCollections", mtest.FirstBatch, bson.D{{Key: "name", Value: "custom_events"}}),
			bson.D{{Key: "ok", Value: 1}, {Key: "ns", Value: mt.DB.Name() + ".custom_events"}, {Key: "count", Value: int32(7)}, {Key: "nindexes", Value: int32(1)}},
		)
		got, err := store.MongoDetail(context.Background())
		if err != nil || len(got) != 1 || got[0].Name != "custom_events" || got[0].Count != 7 {
			mt.Fatalf("MongoDetail() = %+v, %v", got, err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].CommandName != "listCollections" || events[1].CommandName != "collStats" {
			mt.Fatalf("unexpected database commands: %+v", events)
		}
		values, err := events[0].Command.Lookup("filter").Document().Lookup("name").Document().Lookup("$in").Array().Values()
		if err != nil {
			mt.Fatal(err)
		}
		names := make([]string, 0, len(values))
		for _, value := range values {
			names = append(names, value.StringValue())
		}
		if want := []string{"custom_events", "custom_managers"}; !reflect.DeepEqual(names, want) {
			mt.Fatalf("collection allowlist = %v, want %v", names, want)
		}
		if got := events[1].Command.Lookup("collStats").StringValue(); got != "custom_events" {
			mt.Fatalf("collStats collection = %q", got)
		}
	})
	mt.Run("configured collections do not exist", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, detailCollections: []string{"missing"}}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".$cmd.listCollections", mtest.FirstBatch))
		got, err := store.MongoDetail(context.Background())
		if err != nil || got == nil || len(got) != 0 {
			mt.Fatalf("MongoDetail() = %v, %v; want empty slice", got, err)
		}
		if events := mt.GetAllStartedEvents(); len(events) != 1 {
			mt.Fatalf("unexpected stats command for missing collection: %+v", events)
		}
	})
	mt.Run("collection listing error", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, detailCollections: []string{"custom_events"}}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "listing denied"}))
		if _, err := store.MongoDetail(context.Background()); err == nil || !strings.Contains(err.Error(), "listing denied") {
			mt.Fatalf("expected listing error, got %v", err)
		}
	})
	mt.Run("collection stats error", func(mt *mtest.T) {
		store := &BMongo{database: mt.DB, detailCollections: []string{"custom_events"}}
		mt.AddMockResponses(
			mtest.CreateCursorResponse(0, mt.DB.Name()+".$cmd.listCollections", mtest.FirstBatch, bson.D{{Key: "name", Value: "custom_events"}}),
			mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "stats denied"}),
		)
		if _, err := store.MongoDetail(context.Background()); err == nil || !strings.Contains(err.Error(), "stats denied") {
			mt.Fatalf("expected stats error, got %v", err)
		}
	})
}
