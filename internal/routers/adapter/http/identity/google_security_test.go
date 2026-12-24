package identity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/googleAuth"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	"golang.org/x/oauth2"
)

type googleProviderStub struct{ info googleAuth.UserInfo }

func (g googleProviderStub) AuthCodeUrl(string, ...oauth2.AuthCodeOption) string {
	return "https://accounts.google.com/"
}
func (g googleProviderStub) Exchange(context.Context, string) (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "test-token"}, nil
}
func (g googleProviderStub) Response(string) (*googleAuth.UserInfo, error) { return &g.info, nil }
func (g googleProviderStub) ResponseContext(context.Context, string) (*googleAuth.UserInfo, error) {
	return &g.info, nil
}

type googleGatewayStub struct {
	securityLoginGateway
	checkedID    string
	checkedEmail string
}

func (g *googleGatewayStub) ConfigInfo(context.Context) (*capture.Config, error) {
	return &capture.Config{Google: capture.GoogleCredential{CallBackUrl: "https://example.com/api/v1/auth/google/callback"}}, nil
}
func (g *googleGatewayStub) CheckGoogleUser(_ context.Context, email, id string) (*domain.Principal, error) {
	g.checkedID, g.checkedEmail = id, email
	if id != "enrolled-id" {
		return nil, errors.New("provider ID not enrolled")
	}
	return &domain.Principal{AccountID: "account-id", CredentialVersion: "initial"}, nil
}

func TestGoogleLoginRequiresVerifiedEnrolledProviderIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, id, email string
		verified        bool
		want            int
	}{
		{"enrolled", "enrolled-id", "user@example.com", true, 302},
		{"unverified", "enrolled-id", "user@example.com", false, 401},
		{"missing ID", "", "user@example.com", true, 401},
		{"different ID same email", "different-id", "user@example.com", true, 401},
		{"root identity", "enrolled-id", "root", true, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gateway := &googleGatewayStub{}
			manager := tokens.NewManager(securityConfig(), tokens.NewMemoryBackend())
			login := NewLogin(gateway, gateway, securityConfig(), security.Cookie{Name: security.DefaultCookieName}, manager)
			login.oauth = func(*capture.Config) (googleAuth.Provider, error) {
				return googleProviderStub{googleAuth.UserInfo{Id: tc.id, Email: tc.email, VerifiedEmail: tc.verified}}, nil
			}
			r := httptest.NewRequestWithContext(context.Background(), "GET", "/callback?state=expected&code=example", nil)
			r.AddCookie(&http.Cookie{Name: "beanq_oauth_state", Value: "expected"})
			w := httptest.NewRecorder()
			login.GoogleCallBack(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s", w.Code, w.Body)
			}
			var issued bool
			for _, cookie := range w.Result().Cookies() {
				if cookie.Name != security.DefaultCookieName {
					continue
				}
				issued = true
				s, err := manager.Authenticate(context.Background(), cookie.Value)
				if err != nil || s.Subject.Source != tokens.SourceGoogle || gateway.checkedID != "enrolled-id" {
					t.Fatalf("invalid Google session: %v %v", s, err)
				}
			}
			if issued != (tc.want == 302) {
				t.Fatal("unexpected session issuance")
			}
		})
	}
}
