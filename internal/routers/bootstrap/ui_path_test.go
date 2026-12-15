package bootstrap

import (
	"net/url"
	"testing"

	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
)

func TestGoogleLoginDeploymentPath(t *testing.T) {
	for _, prefix := range []string{"", "/ui", "/team/ui"} {
		callback := "https://www.aa.com" + prefix + "/api/v1/auth/google/callback"
		t.Run(prefix, func(t *testing.T) {
			parsed, err := url.Parse(callback)
			if err != nil {
				t.Fatal(err)
			}
			want := "https://www.aa.com" + prefix + "/#/login?authenticated=1"
			if got := identityhttp.GoogleLoginRedirect(parsed); got != want {
				t.Fatalf("redirect = %q, want %q", got, want)
			}
			if got := identityhttp.GoogleOAuthCookiePath(callback); got != parsed.Path {
				t.Fatalf("cookie path = %q, want %q", got, parsed.Path)
			}
			if parsed.String() != callback {
				t.Fatal("callback URL was mutated")
			}
		})
	}
}
