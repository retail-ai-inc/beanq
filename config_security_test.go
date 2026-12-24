package beanq

import (
	"errors"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
)

func TestSecurityConfigLoad(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "env", `{"broker":"redis","redis":{"host":"localhost","port":"6379"},
"security":{"http":{"header":{"hstsMaxAge":0,"contentSecurityPolicy":"default-src 'none'"},
"cookie":{"name":"session","httpOnly":false,"secure":false,"sameSite":"LaX"}}}}`)
	cfg, err := LoadConfig(dir, "", "")
	if err != nil {
		t.Fatal(err)
	}
	settings := cfg.Security.HTTP
	if settings.Header.HSTSMaxAge == nil || *settings.Header.HSTSMaxAge != 0 || settings.Header.ContentSecurityPolicy != "default-src 'none'" ||
		settings.Cookie.Name != "session" || settings.Cookie.SameSite != "lax" || settings.Cookie.HTTPOnly == nil || *settings.Cookie.HTTPOnly || settings.Cookie.Secure == nil || *settings.Cookie.Secure {
		t.Fatalf("unexpected settings: %+v", settings)
	}
	cfg.Mongo = nil
	copyConfig := cloneBeanqConfig(*cfg).Security.HTTP
	if copyConfig.Cookie.Secure == settings.Cookie.Secure || copyConfig.Cookie.HTTPOnly == settings.Cookie.HTTPOnly || copyConfig.Header.HSTSMaxAge == settings.Header.HSTSMaxAge {
		t.Fatal("security pointers shared after cloning")
	}
}

func TestSecurityConfigDefaults(t *testing.T) {
	cfg := BeanqConfig{}
	cfg.ApplyDefaults()
	settings := cfg.Security.HTTP
	if settings.Cookie.Name != "beanq_session" || settings.Cookie.Path != "/" || settings.Cookie.SameSite != "strict" || settings.Cookie.HTTPOnly == nil || !*settings.Cookie.HTTPOnly || settings.Cookie.Secure != nil ||
		settings.Header.HSTSMaxAge != nil || settings.Header.XSSProtection != "" || settings.Header.ContentSecurityPolicy == "" || settings.Header.ContentTypeNosniff != "nosniff" || settings.Header.XFrameOptions != "SAMEORIGIN" || settings.Header.ReferrerPolicy != "strict-origin-when-cross-origin" {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
}

func TestSecurityConfigValidation(t *testing.T) {
	for _, test := range []struct{ input, field string }{
		{`"header":{"hstsMaxAge":-1}`, "header.hstsMaxAge"},
		{`"header":{"xFrameOptions":"foo\nbar"}`, "header"},
		{`"cookie":{"name":"bad name"}`, "cookie.name"},
		{`"cookie":{"sameSite":"invalid"}`, "cookie.sameSite"},
		{`"cookie":{"sameSite":"None","secure":false}`, "cookie.sameSite"},
	} {
		dir := t.TempDir()
		writeConfig(t, dir, "env", `{"broker":"redis","redis":{"host":"localhost","port":"6379"},"security":{"http":{`+test.input+`}}}`)
		_, err := LoadConfig(dir, "", "")
		if !errors.Is(err, berror.ErrInvalidConfig) || !strings.Contains(err.Error(), "security.http."+test.field) {
			t.Errorf("%s: got %v", test.input, err)
		}
	}
}

func TestUISecretsCanOnlyBeSuppliedByDeployment(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "env", `{"broker":"redis","redis":{"host":"localhost","port":"6379","password":""},"mongo":{"password":""},"ui":{"on":true,"jwtKey":"","root":{"username":"admin","password":""}}}`)
	if _, err := LoadConfig(dir, "", ""); err == nil {
		t.Fatal("UI started without deployment credentials")
	}
	t.Setenv("BEANQ_UI_JWT_KEY", strings.Repeat("k", 32))
	t.Setenv("BEANQ_UI_ROOT_PASSWORD", "a-private-admin-password")
	t.Setenv("BEANQ_REDIS_PASSWORD", "private-redis-password")
	t.Setenv("BEANQ_MONGO_PASSWORD", "private-mongo-password")
	cfg, err := LoadConfig(dir, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UI.Host != "127.0.0.1" || cfg.UI.JwtKey != strings.Repeat("k", 32) || cfg.Redis.Password != "private-redis-password" || cfg.Mongo.Password != "private-mongo-password" {
		t.Fatal("deployment overrides not applied")
	}
}
