package bootstrap

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func testRouter(t *testing.T, f fs.FS, m map[string]time.Time, prefix string, cfg ui.Ui) *routing.Router {
	t.Helper()
	d := Dependencies{Assets: f, Modified: m, Prefix: prefix, UI: cfg}
	var r *routing.Router
	app := fxtest.New(t, fx.NopLogger, Module(d), fx.Populate(&r)).RequireStart()
	t.Cleanup(func() { app.RequireStop() })
	return r
}

func TestModuleLifecycle(t *testing.T) {
	for _, d := range []Dependencies{{}, {History: &bmongo.BMongo{}}, {Workflow: &mongo.Collection{}}, {History: &bmongo.BMongo{}, Workflow: &mongo.Collection{}}} {
		d.Assets = fstest.MapFS{}
		var r *routing.Router
		options := fx.Options(fx.NopLogger, Module(d), fx.Populate(&r))
		if err := fx.ValidateApp(options); err != nil {
			t.Fatal(err)
		}
		app := fxtest.New(t, options).RequireStart()
		w := httptest.NewRecorder()
		r.Mux.ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ping", nil))
		app.RequireStop()
		if w.Code != 200 || w.Body.String() != "pong" {
			t.Fatalf("ping: %d %s", w.Code, w.Body)
		}
		if (d.History == nil) != (r.Store == nil) {
			t.Fatal("history configured incorrectly")
		}
	}
}

func TestMissingIdentityGateways(t *testing.T) {
	r := testRouter(t, fstest.MapFS{}, nil, "beanq", authTestConfig())
	for _, path := range []string{"/api/v1/users", "/api/v1/roles", "/api/v1/tenants"} {
		w := httptest.NewRecorder()
		r.Mux.ServeHTTP(w, signedRequest(t, r, http.MethodGet, path, "root"))
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s status=%d", path, w.Code)
		}
	}
}
