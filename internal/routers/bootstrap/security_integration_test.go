//go:build integration || ci

package bootstrap

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/testutil/dbintegration"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func TestPasswordMigrationAndSessionRevocationIntegration(t *testing.T) {
	db := dbintegration.Mongo(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// Give the real UI store its own database-scoped credentials.
	username, password := "ui_test_"+rand.Text(), rand.Text()+rand.Text()
	if err := db.RunCommand(ctx, bson.D{{Key: "createUser", Value: username}, {Key: "pwd", Value: password}, {Key: "roles", Value: bson.A{
		bson.M{"role": "readWrite", "db": db.Name()}, bson.M{"role": "dbAdmin", "db": db.Name()},
	}}}).Err(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := db.RunCommand(cleanup, bson.M{"dropUser": username}).Err(); err != nil {
			t.Error(err)
		}
	})
	dbintegration.ApplyMongoCommand(t, db, "../../../migrations/mongo/20260108003_beanq.managers.up.json")
	roleID, userID := bson.NewObjectID(), bson.NewObjectID()
	if _, err := db.Collection("roles").InsertOne(ctx, bson.M{"_id": roleID, "name": "viewer", "roles": bson.A{int32(22)}}); err != nil {
		t.Fatal(err)
	}
	legacy := bmongo.User{ID: userID, Account: "legacy@example.com", Password: "legacy-password", Type: "normal", Active: 1, RoleId: roleID.Hex(), CreateAt: time.Now(), UpdateAt: time.Now()}
	if _, err := db.Collection("managers").InsertOne(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("config").InsertOne(ctx, bson.M{"_id": "config", "config": bson.M{}}); err != nil {
		t.Fatal(err)
	}
	endpoint, err := url.Parse(os.Getenv("BEANQ_TEST_MONGO_URI"))
	if err != nil {
		t.Fatal(err)
	}
	store := bmongo.NewMongo(endpoint.Hostname(), endpoint.Port(), username, password, db.Name(), map[string]string{"manager": "managers", "roles": "roles", "opt": "opt_logs"}, 10*time.Second, 10, time.Minute)
	snapshot, err := store.ActiveAccount(ctx, legacy.Account)
	if err != nil || snapshot.CredentialVersion == "" || snapshot.ID != userID {
		t.Fatal("UI startup did not migrate the legacy account", err)
	}
	client, prefix := dbintegration.Redis(t)
	secondOptions := *client.Options()
	secondClient := redis.NewClient(&secondOptions)
	t.Cleanup(func() { _ = secondClient.Close() })
	cfg := ui.Ui{JwtKey: rand.Text() + rand.Text(), Issuer: "integration", Subject: "UI", ExpiresAt: time.Hour}
	cfg.Root.UserName, cfg.Root.Password = "root", rand.Text()+rand.Text()
	newRouter := func(client redis.UniversalClient) *routing.Router {
		var router *routing.Router
		deps := Dependencies{Assets: fstest.MapFS{}, Redis: client, History: store, Prefix: prefix, UI: cfg}
		app := fxtest.New(t, fx.NopLogger, Module(deps), fx.Populate(&router)).RequireStart()
		t.Cleanup(func() { app.RequireStop() })
		return router
	}
	first, second := newRouter(client), newRouter(secondClient)
	request := func(router *routing.Router, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.Mux.ServeHTTP(w, req)
		return w
	}
	login := func(router *routing.Router, name, password string) *http.Cookie {
		t.Helper()
		w := request(router, "POST", "/api/v1/auth/login", `{"username":"`+name+`","password":"`+password+`"}`, nil)
		if w.Code != 200 {
			t.Fatalf("login failed: %d %s", w.Code, w.Body)
		}
		for _, cookie := range w.Result().Cookies() {
			if cookie.Name == security.DefaultCookieName {
				return cookie
			}
		}
		t.Fatal("login did not issue a session")
		return nil
	}
	assertStatus := func(router *routing.Router, cookie *http.Cookie, want int) {
		t.Helper()
		w := request(router, "GET", "/api/v1/auth/me", "", cookie)
		if w.Code != want {
			t.Fatalf("session status=%d want=%d body=%s", w.Code, want, w.Body)
		}
	}
	session := login(first, legacy.Account, legacy.Password)
	assertStatus(second, session, 200)
	if w := request(second, "POST", "/api/v1/auth/logout", "", session); w.Code != 200 {
		t.Fatal("logout failed", w.Code, w.Body)
	}
	assertStatus(first, session, 401)
	session = login(first, legacy.Account, legacy.Password)
	root := login(first, cfg.Root.UserName, cfg.Root.Password)
	newPassword := "replacement-private-password"
	if w := request(second, "PATCH", "/api/v1/users/"+userID.Hex(), `{"password":"`+newPassword+`"}`, root); w.Code != 200 {
		t.Fatal("password reset failed", w.Code, w.Body)
	}
	assertStatus(first, session, 401)
	assertStatus(second, session, 401)
	session = login(second, legacy.Account, newPassword)
	assertStatus(first, session, 200)
	if w := request(first, "POST", "/api/v1/auth/login", `{"username":"`+legacy.Account+`","password":"`+legacy.Password+`"}`, nil); w.Code != 401 {
		t.Fatal("old password remained valid", w.Code)
	}
	if err := store.MigrateCredentials(ctx); err != nil {
		t.Fatal(err)
	}
	assertStatus(first, session, 200)
	// An already open stream must also stop after a different UI instance logs out.
	started, done := make(chan struct{}), make(chan struct{})
	streamRequest := httptest.NewRequestWithContext(ctx, "GET", "/stream", nil)
	streamRequest.AddCookie(session)
	streamRequest = streamRequest.WithContext(context.WithValue(streamRequest.Context(), middleware.PolicyKey{}, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: domain.PermissionUserRead}))
	streamResponse := httptest.NewRecorder()
	go func() {
		defer close(done)
		middleware.AuthSSEWithInterval(second.Store, cfg, "security", security.DefaultCookieName, 20*time.Millisecond, second.Sessions)(func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() })(streamResponse, streamRequest)
	}()
	select {
	case <-started:
	case <-done:
		t.Fatal("stream authentication failed", streamResponse.Body.String())
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if w := request(first, "POST", "/api/v1/auth/logout", "", session); w.Code != 200 {
		t.Fatal("logout failed", w.Code, w.Body)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("logout did not stop the open stream")
	}
	if !strings.Contains(streamResponse.Body.String(), "1004") {
		t.Fatal("stream did not report revocation")
	}
	assertStatus(second, session, 401)
	session = login(first, legacy.Account, newPassword)
	if w := request(second, "PATCH", "/api/v1/users/"+userID.Hex(), `{"roleId":""}`, root); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	// Account-only endpoints must reject the old session even when the new role is empty.
	assertStatus(first, session, 401)
	if w := request(second, "PATCH", "/api/v1/users/"+userID.Hex(), `{"roleId":"`+roleID.Hex()+`"}`, root); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	session = login(first, legacy.Account, newPassword)
	if w := request(second, "PATCH", "/api/v1/users/"+userID.Hex(), `{"active":0}`, root); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	assertStatus(first, session, 401)
}
