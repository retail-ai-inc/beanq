package identity

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	client "github.com/retail-ai-inc/beanq/v4/internal/routers/client/identity"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

type securityLoginGateway struct {
	client.LoginGateway
	checks int
}

func (g *securityLoginGateway) CheckUser(context.Context, string, string) (*domain.Principal, error) {
	g.checks++
	return &domain.Principal{AccountID: "user", CredentialVersion: "initial", Permissions: []int{23}}, nil
}
func (g *securityLoginGateway) ConfigInfo(context.Context) (*capture.Config, error) {
	return &capture.Config{}, nil
}
func (g *securityLoginGateway) NodeID(context.Context) string { return "node" }

type securityUserGateway struct {
	domain.UserGateway
	inserts int
}

func (g *securityUserGateway) Add(context.Context, domain.CreateUser) error { g.inserts++; return nil }

func securityConfig() ui.Ui {
	cfg := ui.Ui{JwtKey: strings.Repeat("k", 32), ExpiresAt: time.Hour}
	cfg.Root.UserName, cfg.Root.Password = "root", "a-private-root-password"
	return cfg
}

func TestRootLoginNeverFallsBackToDatabase(t *testing.T) {
	for _, password := range []string{"wrong", "", "a-private-root-password"} {
		gateway := &securityLoginGateway{}
		login := NewLogin(gateway, gateway, securityConfig(), security.Cookie{Name: security.DefaultCookieName}, tokens.NewManager(securityConfig(), tokens.NewMemoryBackend()))
		w := httptest.NewRecorder()
		login.Login(w, httptest.NewRequestWithContext(context.Background(), "POST", "/login", strings.NewReader(`{"username":"root","password":"`+password+`"}`)))
		want := 401
		if password == securityConfig().Root.Password {
			want = 200
		}
		if w.Code != want || gateway.checks != 0 {
			t.Fatalf("status=%d database checks=%d", w.Code, gateway.checks)
		}
		if want != 200 && len(w.Result().Cookies()) != 0 {
			t.Fatal("failed login issued a cookie")
		}
	}
}

func TestRejectReservedAndInvalidAccountsBeforePersistence(t *testing.T) {
	for _, account := range []string{"root", " root ", "not-an-email"} {
		gateway := &securityUserGateway{}
		w := httptest.NewRecorder()
		NewUser(gateway, securityConfig()).Add(w, httptest.NewRequestWithContext(context.Background(), "POST", "/users", strings.NewReader(`{"account":"`+account+`","password":"a-private-user-password"}`)))
		if w.Code != 400 || gateway.inserts != 0 {
			t.Fatalf("account=%q status=%d inserts=%d", account, w.Code, gateway.inserts)
		}
	}
}

type unreadBody struct{ reads int }

func (b *unreadBody) Read([]byte) (int, error) {
	b.reads++
	return 0, errors.New("body must not be read")
}
func (b *unreadBody) Close() error { return nil }

var _ io.ReadCloser = (*unreadBody)(nil)

func TestOAuthRejectsMissingStateWithoutReadingMultipartBody(t *testing.T) {
	gateway := &securityLoginGateway{}
	login := NewLogin(gateway, gateway, securityConfig(), security.Cookie{}, tokens.NewManager(securityConfig(), tokens.NewMemoryBackend()))
	body := &unreadBody{}
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/callback?code=unused", nil)
	r.Body = body
	r.Header.Set("Content-Type", "multipart/form-data; boundary=unused")
	w := httptest.NewRecorder()
	login.GoogleCallBack(w, r)
	if w.Code != 401 || body.reads != 0 {
		t.Fatalf("status=%d body reads=%d", w.Code, body.reads)
	}
}

func TestLogoutRevokesSessionAndClientCannotExtendLifetime(t *testing.T) {
	gateway := &securityLoginGateway{}
	backend := tokens.NewMemoryBackend()
	manager := tokens.NewManager(securityConfig(), backend)
	login := NewLogin(gateway, gateway, securityConfig(), security.Cookie{Name: security.DefaultCookieName}, manager)
	w := httptest.NewRecorder()
	login.Login(w, httptest.NewRequestWithContext(context.Background(), "POST", "/login", strings.NewReader(`{"username":"root","password":"a-private-root-password","expiredDays":30}`)))
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	cookie := w.Result().Cookies()[0]
	session, err := manager.Authenticate(context.Background(), cookie.Value)
	if err != nil || time.Until(session.ExpiresAt.Time) > time.Hour {
		t.Fatalf("session=%v err=%v", session, err)
	}
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/logout", nil)
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	login.Logout(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if _, err := manager.Authenticate(context.Background(), cookie.Value); !errors.Is(err, tokens.ErrSession) {
		t.Fatal("logout retained session", err)
	}
}

func TestLoginAndUnlockAreThrottledDespiteSpoofedForwardedHeaders(t *testing.T) {
	gateway := &securityLoginGateway{}
	manager := tokens.NewManager(securityConfig(), tokens.NewMemoryBackend())
	login := NewLogin(gateway, gateway, securityConfig(), security.Cookie{}, manager)
	for i := range 11 {
		r := httptest.NewRequestWithContext(context.Background(), "POST", "/login", strings.NewReader(`{"username":"root","password":"wrong"}`))
		r.Header.Set("X-Forwarded-For", fmt.Sprintf("192.0.2.%d", i))
		w := httptest.NewRecorder()
		login.Login(w, r)
		want := 401
		if i == 10 {
			want = 429
		}
		if w.Code != want {
			t.Fatalf("attempt %d status=%d", i, w.Code)
		}
	}
	user := NewUser(nil, securityConfig(), manager)
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/check-password", strings.NewReader(`{"password":"wrong"}`))
	r = r.WithContext(context.WithValue(r.Context(), middleware.UserName, "root"))
	w := httptest.NewRecorder()
	user.Check(w, r)
	if w.Code != 429 {
		t.Fatal("unlock bypassed the credential budget", w.Code)
	}
}
