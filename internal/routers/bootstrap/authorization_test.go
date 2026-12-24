package bootstrap

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeAuthorizationStore struct {
	mu                              sync.Mutex
	user                            *bmongo.User
	permissions                     []int
	accountErr, roleErr             error
	accountCalls, roleCalls, audits int
}

func activeStore(permissions ...int) *fakeAuthorizationStore {
	return &fakeAuthorizationStore{user: &bmongo.User{ID: bson.ObjectID{1}, CredentialVersion: "initial", Account: "user@example.com", Active: 1, RoleId: "role"}, permissions: permissions}
}

func (s *fakeAuthorizationStore) ActiveAccount(context.Context, string) (*bmongo.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accountCalls++
	if s.user == nil {
		return nil, s.accountErr
	}
	copy := *s.user
	return &copy, s.accountErr
}

func (s *fakeAuthorizationStore) RolePermissions(context.Context, string) ([]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roleCalls++
	return append([]int(nil), s.permissions...), s.roleErr
}

func (s *fakeAuthorizationStore) AddOptLog(context.Context, map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits++
	return nil
}

func authTestConfig() ui.Ui {
	config := ui.Ui{}
	config.Root.UserName = "root"
	config.JwtKey = "permission-test-key"
	return config
}

func signedRequest(t *testing.T, router *routing.Router, method, path, username string) *http.Request {
	t.Helper()
	manager := tokens.NewManager(router.Config, router.Sessions)
	subject := tokens.Subject{UserName: username, AccountID: (bson.ObjectID{1}).Hex(), Version: "initial", Source: tokens.SourceLocal}
	if username == router.Config.Root.UserName {
		subject = manager.RootSubject()
	}
	token, _, err := manager.Issue(context.Background(), subject, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	return request
}

func TestProtectedRouteDeniesBeforeBusinessHandler(t *testing.T) {
	cases := []struct {
		name  string
		store *fakeAuthorizationStore
		want  int
	}{
		{"no-permission", activeStore(int(identity.PermissionRedisKeyRead)), http.StatusForbidden},
		{"inactive", &fakeAuthorizationStore{user: &bmongo.User{Active: 0}}, http.StatusUnauthorized},
		{"deleted", &fakeAuthorizationStore{accountErr: bmongo.ErrInactiveAccount}, http.StatusUnauthorized},
		{"account-storage-error", &fakeAuthorizationStore{accountErr: errors.New("database secret")}, http.StatusServiceUnavailable},
		{"role-storage-error", func() *fakeAuthorizationStore {
			s := activeStore()
			s.roleErr = errors.New("database secret")
			return s
		}(), http.StatusServiceUnavailable},
		{"role-deleted", func() *fakeAuthorizationStore { s := activeStore(); s.roleErr = bmongo.ErrRoleUnavailable; return s }(), http.StatusForbidden},
		{"storage-unconfigured", nil, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := routing.NewRouter()
			router.Config = authTestConfig()
			if tc.store != nil {
				router.Store = mongostore.Accounts{AccountStore: tc.store}
			}
			called := false
			router.Protected("DELETE /api/v1/redis/keys/{key}", identity.PermissionRedisKeyDelete, func(http.ResponseWriter, *http.Request) { called = true })
			request := signedRequest(t, router, http.MethodDelete, "/api/v1/redis/keys/beanq:test", "user@example.com")
			request.Header.Set("X-Role-Id", "40")
			recorder := httptest.NewRecorder()
			router.Mux.ServeHTTP(recorder, request)
			if recorder.Code != tc.want || called {
				t.Fatalf("status=%d called=%v body=%s", recorder.Code, called, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), "database secret") {
				t.Fatal("database error leaked")
			}
			if tc.store != nil && tc.store.audits != 0 {
				t.Fatal("denied request executed audit/business path")
			}
		})
	}
}

func TestAuthorizationSnapshotAndRevocation(t *testing.T) {
	store := activeStore(int(identity.PermissionRedisLogRetry))
	router := routing.NewRouter()
	router.Store = mongostore.Accounts{AccountStore: store}
	router.Config = authTestConfig()
	calls := 0
	router.Protected("POST /retry", identity.PermissionRedisLogRetry, func(w http.ResponseWriter, r *http.Request) {
		calls++
		actor := r.Context().Value(middleware.PrincipalKey{}).(*middleware.Principal)
		if actor.Username != "user@example.com" || r.Context().Value(middleware.UserName) != "user@example.com" {
			t.Fatal("missing principal")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	request := signedRequest(t, router, http.MethodPost, "/retry", "user@example.com")
	for i, want := range []int{http.StatusNoContent, http.StatusForbidden, http.StatusUnauthorized} {
		recorder := httptest.NewRecorder()
		router.Mux.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("request %d status=%d", i, recorder.Code)
		}
		if i == 0 {
			if store.accountCalls != 1 || store.roleCalls != 1 {
				t.Fatal("authorization repeated database lookups")
			}
			store.permissions = nil
		} else if i == 1 {
			store.user.Active = 0
		}
	}
	if calls != 1 {
		t.Fatalf("business handler executed %d times", calls)
	}
}

func TestAccountRouteChecksStateWithoutRequiringRole(t *testing.T) {
	store := activeStore()
	store.roleErr = bmongo.ErrRoleUnavailable
	router := routing.NewRouter()
	router.Store = mongostore.Accounts{AccountStore: store}
	router.Config = authTestConfig()
	router.Account("POST /self", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	request := signedRequest(t, router, http.MethodPost, "/self", "user@example.com")
	recorder := httptest.NewRecorder()
	router.Mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent || store.roleCalls != 0 {
		t.Fatalf("status=%d roleCalls=%d", recorder.Code, store.roleCalls)
	}
	store.user.Active = 0
	recorder = httptest.NewRecorder()
	router.Mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("inactive account status=%d", recorder.Code)
	}
}

func TestMissingPolicyDeniedEvenForRoot(t *testing.T) {
	router := routing.NewRouter()
	router.Config = authTestConfig()
	recorder := httptest.NewRecorder()
	middleware.Auth(nil, authTestConfig(), middleware.AuthCookieName, router.Sessions)(func(http.ResponseWriter, *http.Request) { t.Fatal("unclassified route ran") })(recorder, signedRequest(t, router, http.MethodGet, "/unclassified", "root"))
	if recorder.Code != http.StatusForbidden {
		t.Fatal(recorder.Code)
	}
}

func TestInvalidRouteRegistrationFailsImmediately(t *testing.T) {
	for _, kind := range []string{"unclassified", "zero", "unknown"} {
		t.Run(kind, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid registration did not panic")
				}
			}()
			router := routing.NewRouter()
			handler := func(http.ResponseWriter, *http.Request) {}
			switch kind {
			case "unclassified":
				router.HandleFunc("GET /test", handler)
			case "zero":
				router.Protected("GET /test", 0, handler)
			case "unknown":
				router.Stream("GET /test", 999, "test", handler)
			}
		})
	}
}

func TestRootUsesDeclaredPermissionsWithoutMongo(t *testing.T) {
	router := routing.NewRouter()
	router.Config = authTestConfig()
	router.Protected("DELETE /key", identity.PermissionRedisKeyDelete, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	recorder := httptest.NewRecorder()
	router.Mux.ServeHTTP(recorder, signedRequest(t, router, http.MethodDelete, "/key", "root"))
	if recorder.Code != http.StatusNoContent {
		t.Fatal(recorder.Body.String())
	}
}

func TestProductionRoutesHaveExplicitPolicies(t *testing.T) {
	assets := fstest.MapFS{"ui/index.html": &fstest.MapFile{Data: []byte("ok")}}
	router := testRouter(t, fs.FS(assets), map[string]time.Time{"/index.html": time.Now()}, "beanq", authTestConfig())
	public := map[string]bool{"GET /": true, "GET /ping": true, "POST /api/v1/auth/login": true, "POST /api/v1/auth/logout": true,
		"GET /api/v1/auth/google": true, "GET /api/v1/auth/google/callback": true, "GET /api/v1/auth/google/config": true, "GET /login/allowGoogle": true,
		"GET /src/layout/main.vue": true, "GET /src/pages/login.vue": true}
	account := map[string]bool{"GET /api/v1/auth/me": true, "POST /api/v1/users/check-password": true}
	for pattern, policy := range router.Policies {
		if pattern == "GET /src/{path...}" {
			if policy.Mode != middleware.AccessAccount {
				t.Fatalf("management assets must require account: %s", pattern)
			}
			continue
		}
		if public[pattern] {
			if policy.Mode != middleware.AccessPublic {
				t.Fatal(pattern)
			}
			continue
		}
		if account[pattern] {
			if policy.Mode != middleware.AccessAccount {
				t.Fatal(pattern)
			}
			continue
		}
		if policy.Mode != middleware.AccessPermission || !policy.Permission.Valid() {
			t.Fatalf("unprotected route %s", pattern)
		}
		// Every administrative route must reject anonymous requests before touching storage.
		parts := strings.SplitN(pattern, " ", 2)
		path := strings.ReplaceAll(strings.ReplaceAll(parts[1], "{id}", "id"), "{key}", "key")
		recorder := httptest.NewRecorder()
		router.Mux.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), parts[0], path, nil))
		// SSE retains the existing HTTP 200 + auth error event protocol.
		if recorder.Code != http.StatusUnauthorized && !strings.Contains(recorder.Body.String(), "1004") {
			t.Fatalf("anonymous route %s: %d %s", pattern, recorder.Code, recorder.Body.String())
		}
	}
	expected := map[string]middleware.Permission{
		"GET /api/v1/redis/keys": identity.PermissionRedisKeyRead, "DELETE /api/v1/redis/keys/{key}": identity.PermissionRedisKeyDelete,
		"GET /api/v1/logs": identity.PermissionRedisLogRead, "GET /api/v1/logs/{id}": identity.PermissionRedisLogRead,
		"DELETE /api/v1/logs/{id}": identity.PermissionRedisLogDelete, "POST /api/v1/logs/{id}/retry": identity.PermissionRedisLogRetry,
		"POST /api/v1/notifications/test": identity.PermissionConfig, "GET /api/v1/clients": identity.PermissionRedisInfo,
		"GET /api/v1/nodes": identity.PermissionRedisInfo, "GET /api/v1/dashboard/metrics": identity.PermissionHome,
		"GET /api/v1/pods": identity.PermissionHome, "GET /api/v1/dashboard/pods/stream": identity.PermissionHome,
	}
	for pattern, permission := range expected {
		if router.Policies[pattern].Permission != permission {
			t.Fatalf("wrong policy: %s", pattern)
		}
	}
}

func TestSSERevocationUsesCurrentAccountAndPermissions(t *testing.T) {
	for _, disable := range []bool{false, true} {
		t.Run(map[bool]string{false: "role-revoked", true: "account-disabled"}[disable], func(t *testing.T) {
			store := activeStore(int(identity.PermissionRedisMonitor))
			router := routing.NewRouter()
			router.Config = authTestConfig()
			request := signedRequest(t, router, http.MethodGet, "/stream", "user@example.com")
			request = request.WithContext(context.WithValue(request.Context(), middleware.PolicyKey{}, middleware.AccessPolicy{Mode: middleware.AccessPermission, Permission: identity.PermissionRedisMonitor}))
			recorder := httptest.NewRecorder()
			middleware.AuthSSEWithInterval(mongostore.Accounts{AccountStore: store}, authTestConfig(), "redis_monitor", middleware.AuthCookieName, time.Millisecond, router.Sessions)(func(w http.ResponseWriter, r *http.Request) {
				store.mu.Lock()
				if disable {
					store.user.Active = 0
				} else {
					store.permissions = nil
				}
				store.mu.Unlock()
				awaitSSECancellation(t, r.Context())
				if _, err := w.Write([]byte("secret")); err == nil {
					t.Error("revoked stream accepted data")
				}
			})(recorder, request)
			if strings.Contains(recorder.Body.String(), "secret") || !strings.Contains(recorder.Body.String(), "1004") {
				t.Fatal(recorder.Body.String())
			}
		})
	}
}

func TestSessionInfoReturnsExplicitRootAndEmptyPermissions(t *testing.T) {
	for _, root := range []bool{false, true} {
		router := routing.NewRouter()
		router.Config = authTestConfig()
		store := activeStore()
		if !root {
			router.Store = mongostore.Accounts{AccountStore: store}
		}
		router.Account("GET /me", router.SessionInfo)
		username := "user@example.com"
		if root {
			username = "root"
		}
		recorder := httptest.NewRecorder()
		router.Mux.ServeHTTP(recorder, signedRequest(t, router, http.MethodGet, "/me", username))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"roles":[]`) {
			t.Fatal(recorder.Body.String())
		}
		if !root && (store.accountCalls != 1 || store.roleCalls != 1) {
			t.Fatal("session repeated account lookup")
		}
	}
}
