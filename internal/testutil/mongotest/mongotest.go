// Package mongotest provides isolated MongoDB wire-response tests without a server.
//
// The experimental drivertest and xoptions APIs are confined to this test helper.
// Recheck their compatibility when upgrading the pinned MongoDB driver version.
package mongotest

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/drivertest"
	"go.mongodb.org/mongo-driver/v2/x/mongo/driver/xoptions"
)

// T owns a client, mock response queue, and command events for one subtest.
type T struct {
	*testing.T
	DB         *mongo.Database
	Client     *mongo.Client
	deployment *drivertest.MockDeployment
	mu         sync.Mutex
	events     []*event.CommandStartedEvent
}

// New creates a test group. Run initializes a fresh client for each subtest.
func New(t *testing.T) *T {
	t.Helper()
	return &T{T: t}
}

// Run executes fn with an independent mock deployment and cleans up its client.
func (mt *T) Run(name string, fn func(*T)) bool {
	mt.Helper()
	return mt.T.Run(name, func(t *testing.T) {
		child := &T{T: t, deployment: drivertest.NewMockDeployment()}
		opts := options.Client().
			SetBSONOptions(&options.BSONOptions{DefaultDocumentM: true}).
			SetMonitor(&event.CommandMonitor{Started: func(_ context.Context, ev *event.CommandStartedEvent) {
				snapshot := *ev
				// The driver may reuse the command buffer after the callback.
				snapshot.Command = append(bson.Raw(nil), ev.Command...)
				child.mu.Lock()
				child.events = append(child.events, &snapshot)
				child.mu.Unlock()
			}})
		if err := xoptions.SetInternalClientOptions(opts, "deployment", child.deployment); err != nil {
			t.Fatal(err)
		}
		client, err := mongo.Connect(opts)
		if err != nil {
			t.Fatal(err)
		}
		child.Client = client
		child.DB = client.Database("beanq_test")
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := client.Disconnect(ctx); err != nil {
				t.Error(err)
			}
		})
		fn(child)
	})
}

// AddMockResponses appends server replies in the order commands will consume them.
func (mt *T) AddMockResponses(responses ...bson.D) {
	mt.deployment.AddResponses(responses...)
}

// GetStartedEvent consumes the oldest captured command, or returns nil.
func (mt *T) GetStartedEvent() *event.CommandStartedEvent {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	if len(mt.events) == 0 {
		return nil
	}
	ev := mt.events[0]
	mt.events = mt.events[1:]
	return ev
}

// GetAllStartedEvents returns a snapshot of the remaining command events.
func (mt *T) GetAllStartedEvents() []*event.CommandStartedEvent {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	return append([]*event.CommandStartedEvent(nil), mt.events...)
}

const FirstBatch = "firstBatch"

type CommandError struct {
	Code    int32
	Message string
}

// CreateCursorResponse builds a cursor reply, including an empty batch if needed.
func CreateCursorResponse(id int64, ns, batchName string, docs ...bson.D) bson.D {
	batch := make(bson.A, 0, len(docs))
	for _, doc := range docs {
		batch = append(batch, doc)
	}
	return bson.D{
		{Key: "ok", Value: 1},
		{Key: "cursor", Value: bson.D{
			{Key: "id", Value: id},
			{Key: "ns", Value: ns},
			{Key: batchName, Value: batch},
		}},
	}
}

// CreateCommandErrorResponse builds a failed command reply.
func CreateCommandErrorResponse(err CommandError) bson.D {
	return bson.D{
		{Key: "ok", Value: 0},
		{Key: "code", Value: err.Code},
		{Key: "errmsg", Value: err.Message},
	}
}
