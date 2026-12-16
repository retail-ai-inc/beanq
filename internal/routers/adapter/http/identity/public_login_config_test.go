package identity

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/internal/capture"
)

func TestPublicLoginConfigOnlyExposesAllowedFields(t *testing.T) {
	config := &capture.Config{
		// #nosec G101 -- Deliberately fake credentials verify that the public response excludes secrets.
		Google:          capture.GoogleCredential{ClientId: "private-client-id", ClientSecret: "oauth-secret-value", CallBackUrl: "https://internal.example/callback"},
		GoogleReCAPTCHA: capture.GoogleReCAPTCHA{Active: true, SiteKey: "public-site-key", ApiKey: "recaptcha-secret-value", ProjectId: "private-project"},
		Slack:           capture.Slack{BotAuthToken: "slack-secret-value"},
	}
	encoded, err := json.Marshal(publicLoginConfig(config))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"google": map[string]any{"enabled": true}, "googleReCAPTCHA": map[string]any{"active": true, "siteKey": "public-site-key"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected public response: %s", encoded)
	}
	for _, secret := range []string{"clientSecret", "apiKey", "oauth-secret-value", "recaptcha-secret-value", "private-client-id", "private-project", "slack-secret-value"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("public response leaked %s", secret)
		}
	}
	// The public view must not remove credentials needed for server-side OAuth.
	if config.Google.ClientSecret != "oauth-secret-value" {
		t.Fatal("stored credentials mutated")
	}
}

func TestPublicGoogleEnabledRequiresAllCredentials(t *testing.T) {
	for _, missing := range []string{"none", "clientId", "clientSecret", "callback", "nil"} {
		t.Run(missing, func(t *testing.T) {
			config := &capture.Config{Google: capture.GoogleCredential{ClientId: "id", ClientSecret: "secret", CallBackUrl: "https://example.com/callback"}}
			switch missing {
			case "clientId":
				config.Google.ClientId = " "
			case "clientSecret":
				config.Google.ClientSecret = ""
			case "callback":
				config.Google.CallBackUrl = "\t"
			case "nil":
				config = nil
			}
			if got := publicLoginConfig(config).Google.Enabled; got != (missing == "none") {
				t.Fatalf("enabled=%v", got)
			}
		})
	}
}
