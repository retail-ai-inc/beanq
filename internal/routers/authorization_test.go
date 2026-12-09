package routers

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

	"github.com/golang-jwt/jwt/v5"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
)

type fakeAuthorizationStore struct {
	mu                              sync.Mutex
	user                            *bmongo.User
	permissions                     []int
	accountErr, roleErr             error
	accountCalls, roleCalls, audits int
}

func activeStore(permissions ...int) *fakeAuthorizationStore {
	return &fakeAuthorizationStore{user: &bmongo.User{Account: "user@example.com", Active: 1, RoleId: "role"}, permissions: permissions}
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
func signedRequest(t *testing.T, method, path, username string) *http.Request {
	t.Helper()
	token, err := bjwt.MakeHsToken(bjwt.Claim{UserName: username, RegisteredClaims: jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}, []byte(authTestConfig().JwtKey))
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
		{"no-permission", activeStore(int(PermissionRedisKeyRead)), http.StatusForbidden},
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
			router := NewRouter()
			router.config = authTestConfig()
			if tc.store != nil {
				router.store = tc.store
			}
			called := false
			router.Protected("DELETE /api/v1/redis/keys/{key}", PermissionRedisKeyDelete, func(http.ResponseWriter, *http.Request) { called = true })
			request := signedRequest(t, http.MethodDelete, "/api/v1/redis/keys/beanq:test", "user@example.com")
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
	store := activeStore(int(PermissionRedisLogRetry))
	router := NewRouter()
	router.store = store
	router.config = authTestConfig()
	calls := 0
	router.Protected("POST /retry", PermissionRedisLogRetry, func(w http.ResponseWriter, r *http.Request) {
		calls++
		actor := r.Context().Value(principalKey{}).(*principal)
		if actor.Username != "user@example.com" || r.Context().Value(UserName) != "user@example.com" {
			t.Fatal("missing principal")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	request := signedRequest(t, http.MethodPost, "/retry", "user@example.com")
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
	router := NewRouter()
	router.store = store
	router.config = authTestConfig()
	router.Account("POST /self", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	request := signedRequest(t, http.MethodPost, "/self", "user@example.com")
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
	recorder := httptest.NewRecorder()
	Auth(nil, authTestConfig())(func(http.ResponseWriter, *http.Request) { t.Fatal("unclassified route ran") })(recorder, signedRequest(t, http.MethodGet, "/unclassified", "root"))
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
			router := NewRouter()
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
	router := NewRouter()
	router.config = authTestConfig()
	router.Protected("DELETE /key", PermissionRedisKeyDelete, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	recorder := httptest.NewRecorder()
	router.Mux.ServeHTTP(recorder, signedRequest(t, http.MethodDelete, "/key", "root"))
	if recorder.Code != http.StatusNoContent {
		t.Fatal(recorder.Body.String())
	}
}

func TestProductionRoutesHaveExplicitPolicies(t *testing.T) {
	assets := fstest.MapFS{"ui/index.html": &fstest.MapFile{Data: []byte("ok")}}
	router := RouterList(fs.FS(assets), map[string]time.Time{"/index.html": time.Now()}, nil, nil, nil, "beanq", authTestConfig())
	public := map[string]bool{"GET /": true, "GET /ping": true, "POST /api/v1/auth/login": true, "POST /api/v1/auth/logout": true,
		"GET /api/v1/auth/google": true, "GET /api/v1/auth/google/callback": true, "GET /api/v1/auth/google/config": true, "GET /login/allowGoogle": true,
		"GET /src/layout/main.vue": true, "GET /src/pages/login.vue": true}
	account := map[string]bool{"GET /api/v1/auth/me": true, "POST /api/v1/users/check-password": true}
	for pattern, policy := range router.policies {
		if pattern == "GET /src/{path...}" {
			if policy.mode != accessAccount {
				t.Fatalf("management assets must require account: %s", pattern)
			}
			continue
		}
		if public[pattern] {
			if policy.mode != accessPublic {
				t.Fatal(pattern)
			}
			continue
		}
		if account[pattern] {
			if policy.mode != accessAccount {
				t.Fatal(pattern)
			}
			continue
		}
		if policy.mode != accessPermission || !validPermission(policy.permission) {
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
	expected := map[string]Permission{
		"GET /api/v1/redis/keys": PermissionRedisKeyRead, "DELETE /api/v1/redis/keys/{key}": PermissionRedisKeyDelete,
		"GET /api/v1/logs": PermissionRedisLogRead, "GET /api/v1/logs/{id}": PermissionRedisLogRead,
		"DELETE /api/v1/logs/{id}": PermissionRedisLogDelete, "POST /api/v1/logs/{id}/retry": PermissionRedisLogRetry,
		"POST /api/v1/notifications/test": PermissionConfig, "GET /api/v1/clients": PermissionRedisInfo,
		"GET /api/v1/nodes": PermissionRedisInfo, "GET /api/v1/dashboard/metrics": PermissionHome,
		"GET /api/v1/pods": PermissionHome, "GET /api/v1/dashboard/pods/stream": PermissionHome,
	}
	for pattern, permission := range expected {
		if router.policies[pattern].permission != permission {
			t.Fatalf("wrong policy: %s", pattern)
		}
	}
}

func TestSSERevocationUsesCurrentAccountAndPermissions(t *testing.T) {
	for _, disable := range []bool{false, true} {
		t.Run(map[bool]string{false: "role-revoked", true: "account-disabled"}[disable], func(t *testing.T) {
			store := activeStore(int(PermissionRedisMonitor))
			request := signedRequest(t, http.MethodGet, "/stream", "user@example.com")
			request = request.WithContext(context.WithValue(request.Context(), policyKey{}, accessPolicy{mode: accessPermission, permission: PermissionRedisMonitor}))
			recorder := httptest.NewRecorder()
			authSSE(store, authTestConfig(), "redis_monitor", time.Millisecond)(func(w http.ResponseWriter, r *http.Request) {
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
		router := NewRouter()
		router.config = authTestConfig()
		store := activeStore()
		if !root {
			router.store = store
		}
		router.Account("GET /me", router.sessionInfo)
		username := "user@example.com"
		if root {
			username = "root"
		}
		recorder := httptest.NewRecorder()
		router.Mux.ServeHTTP(recorder, signedRequest(t, http.MethodGet, "/me", username))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"roles":[]`) {
			t.Fatal(recorder.Body.String())
		}
		if !root && (store.accountCalls != 1 || store.roleCalls != 1) {
			t.Fatal("session repeated account lookup")
		}
	}
}
