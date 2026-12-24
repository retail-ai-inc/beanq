package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

func TestPasswordUnlockRootWithoutMongo(t *testing.T) {
	config := ui.Ui{JwtKey: "unlock-test-key"}
	config.Root.UserName = "root"
	config.Root.Password = "correct"
	router := testRouter(t, fstest.MapFS{}, nil, "test", config)
	for _, tc := range []struct {
		name     string
		password string
		expired  bool
		want     int
	}{
		{"correct password", "correct", false, http.StatusOK},
		{"incorrect password keeps session", "wrong", false, http.StatusForbidden},
		{"empty password", "", false, http.StatusForbidden},
		{"expired session cannot unlock", "correct", true, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expires := time.Now().Add(time.Hour)
			if tc.expired {
				expires = time.Now().Add(-time.Minute)
			}
			manager := tokens.NewManager(config, router.Sessions)
			token, _, err := manager.Issue(context.Background(), manager.RootSubject(), time.Hour)
			if tc.expired {
				token, err = bjwt.MakeHsToken(bjwt.Claim{UserName: "root", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expires)}}, []byte(config.JwtKey))
			}
			if err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/users/check-password", strings.NewReader(
				`{"password":"`+tc.password+`"}`))
			req.AddCookie(&http.Cookie{Name: middleware.AuthCookieName, Value: token})
			res := httptest.NewRecorder()
			router.Mux.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
			}
		})
	}
}

func TestPasswordUnlockMissingAccountStorage(t *testing.T) {
	handler := identityhttp.NewUser(nil, ui.Ui{})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(`{"password":"secret"}`))
	req = req.WithContext(context.WithValue(req.Context(), middleware.UserName, "user@example.com"))
	res := httptest.NewRecorder()
	handler.Check(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", res.Code)
	}
}
