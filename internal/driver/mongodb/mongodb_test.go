package mongodb

import (
	"errors"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4/database"
	mtest "github.com/retail-ai-inc/beanq/v4/internal/testutil/mongotest"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestOpenRequiresExistingClient(t *testing.T) {
	// Even a valid URI must not create a connection or parse migration options.
	driver, err := (&Mongo{}).Open("mongodb://localhost:27017/beanq_logs")
	if driver != nil || !errors.Is(err, ErrOpenUnsupported) {
		t.Fatalf("Open() = %v, %v; want nil, ErrOpenUnsupported", driver, err)
	}
}

func TestWithInstanceConfig(t *testing.T) {
	if _, err := WithInstance(nil, nil); !errors.Is(err, ErrNilConfig) {
		t.Fatal(err)
	}
	if _, err := WithInstance(nil, &Config{}); !errors.Is(err, ErrNoDatabaseName) {
		t.Fatal(err)
	}
}

func TestMigrationVersionAndCommands(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("version state and ordered Extended JSON commands", func(mt *mtest.T) {
		ns := mt.DB.Name() + ".schema_migrations"
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		driver, err := WithInstance(mt.Client, &Config{DatabaseName: mt.DB.Name()})
		if err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(
			bson.D{{Key: "ok", Value: 1}},
			bson.D{{Key: "ok", Value: 1}, {Key: "n", Value: 1}},
			mtest.CreateCursorResponse(0, ns, mtest.FirstBatch,
				bson.D{{Key: "version", Value: 42}, {Key: "dirty", Value: true}}),
		)
		if err := driver.SetVersion(42, true); err != nil {
			mt.Fatal(err)
		}
		version, dirty, err := driver.Version()
		if err != nil || version != 42 || !dirty {
			mt.Fatalf("version=%d dirty=%v err=%v", version, dirty, err)
		}
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}}, bson.D{{Key: "ok", Value: 1}})
		if err := driver.Run(strings.NewReader(
			`[{"create":"events"},{"createIndexes":"events","indexes":[{"key":{"id":1},"name":"id_1"}]}]`,
		)); err != nil {
			mt.Fatal(err)
		}
		events := mt.GetAllStartedEvents()
		if n := len(events); n < 2 || events[n-2].CommandName != "create" || events[n-1].CommandName != "createIndexes" {
			mt.Fatalf("unexpected migration commands: %+v", events)
		}
		mt.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 13, Message: "denied"}))
		if err := driver.Run(strings.NewReader(`[{"drop":"events"}]`)); err == nil {
			mt.Fatal("migration command error was ignored")
		}
	})
	mt.Run("empty version and local lock state", func(mt *mtest.T) {
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".schema_migrations", mtest.FirstBatch))
		driver, err := WithInstance(mt.Client, &Config{DatabaseName: mt.DB.Name()})
		if err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+".schema_migrations", mtest.FirstBatch))
		v, dirty, err := driver.Version()
		if err != nil || v != database.NilVersion || dirty {
			mt.Fatalf("%d %v %v", v, dirty, err)
		}
		if err := driver.Lock(); err != nil {
			mt.Fatal(err)
		}
		if err := driver.Lock(); !errors.Is(err, database.ErrLocked) {
			mt.Fatal(err)
		}
		if err := driver.Unlock(); err != nil {
			mt.Fatal(err)
		}
		if err := driver.Unlock(); !errors.Is(err, database.ErrNotLocked) {
			mt.Fatal(err)
		}
	})
}

// Transaction callbacks changed from mongo.SessionContext to context.Context in v2.
// Verify that commands and commit still share the transaction session.
func TestMigrationTransactionSession(t *testing.T) {
	mt := mtest.New(t)
	mt.Run("commands and commit share session", func(mt *mtest.T) {
		driver := &Mongo{client: mt.Client, db: mt.DB, config: &Config{TransactionMode: true}}
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 1}}, bson.D{{Key: "ok", Value: 1}})
		if err := driver.Run(strings.NewReader(`[{"insert":"events","documents":[{"value":1}]}]`)); err != nil {
			mt.Fatal(err)
		}
		events := mt.GetAllStartedEvents()
		if len(events) != 2 || events[0].CommandName != "insert" || events[1].CommandName != "commitTransaction" {
			mt.Fatalf("unexpected transaction commands: %+v", events)
		}
		for _, ev := range events {
			if _, err := ev.Command.LookupErr("lsid"); err != nil {
				mt.Fatal(err)
			}
			if ev.Command.Lookup("autocommit").Boolean() {
				mt.Fatal("transaction command enabled autocommit")
			}
		}
		if events[0].Command.Lookup("txnNumber").Int64() != events[1].Command.Lookup("txnNumber").Int64() {
			mt.Fatal("commit used a different transaction")
		}
	})
}
