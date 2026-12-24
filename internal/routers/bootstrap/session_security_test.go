package bootstrap

import (
	"net/http"
	"net/http/httptest"
	"testing"

	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	mongostore "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCredentialChangesAndAccountReplacementRevokeSession(t *testing.T) {
	for _, change := range []string{"password-reset", "account-replaced"} {
		t.Run(change, func(t *testing.T) {
			store := activeStore()
			router := routing.NewRouter()
			router.Config = authTestConfig()
			router.Store = mongostore.Accounts{AccountStore: store}
			calls := 0
			router.Account("GET /account", func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(204) })
			req := signedRequest(t, router, "GET", "/account", "user@example.com")
			w := httptest.NewRecorder()
			router.Mux.ServeHTTP(w, req)
			if w.Code != 204 {
				t.Fatalf("valid session rejected: %d %s", w.Code, w.Body)
			}
			if change == "password-reset" {
				store.user.CredentialVersion = "new-version"
			} else {
				store.user.ID = bson.NewObjectID()
			}
			w = httptest.NewRecorder()
			router.Mux.ServeHTTP(w, req)
			if w.Code != 401 || calls != 1 {
				t.Fatalf("old session accepted: %d calls=%d", w.Code, calls)
			}
		})
	}
}

func TestRevokedSessionCannotAccessAccount(t *testing.T) {
	router := routing.NewRouter()
	router.Config = authTestConfig()
	req := signedRequest(t, router, "GET", "/account", "root")
	cookieToken := req.Header.Get("Authorization")[7:]
	manager := tokens.NewManager(router.Config, router.Sessions)
	if err := manager.Revoke(req.Context(), cookieToken); err != nil {
		t.Fatal(err)
	}
	router.Account("GET /account", func(http.ResponseWriter, *http.Request) { t.Fatal("revoked session authorized") })
	w := httptest.NewRecorder()
	router.Mux.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatal(w.Code)
	}
}
