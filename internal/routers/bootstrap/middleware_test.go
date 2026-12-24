package bootstrap

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	workflowhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/workflow"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

type deadlineRecorder struct {
	*httptest.ResponseRecorder
	deadline time.Time
	called   bool
}

func TestHeaderRuleAllowsBootstrapDataImages(t *testing.T) {
	res := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	var cfg security.HTTP
	cfg.ApplyDefaults()
	middleware.HeaderRule(cfg.Header)(func(http.ResponseWriter, *http.Request) {})(res, req)

	policy := res.Header().Get("Content-Security-Policy")
	if !strings.Contains(policy, "img-src 'self' data:") {
		t.Fatalf("CSP does not allow Bootstrap data images: %q", policy)
	}
	if strings.Contains(policy, "script-src 'self' data:") {
		t.Fatalf("CSP unexpectedly allows data scripts: %q", policy)
	}
	if !strings.Contains(policy, "https://www.google.com") || !strings.Contains(policy, "https://www.gstatic.com") {
		t.Fatalf("CSP does not allow Google reCAPTCHA scripts: %q", policy)
	}
	if !strings.Contains(policy, "frame-src https://www.google.com") {
		t.Fatalf("CSP does not allow Google reCAPTCHA frames: %q", policy)
	}
}

func (w *deadlineRecorder) SetWriteDeadline(deadline time.Time) error {
	w.deadline = deadline
	w.called = true
	return nil
}

func TestAuthTokenPrefersAuthorizationBearer(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?token=query-token", nil)
	req.Header.Set("Authorization", "Bearer header-token")

	token, err := middleware.AuthToken(req, middleware.AuthCookieName)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token != "header-token" {
		t.Fatalf("expected header token, got %q", token)
	}
}

func TestAuthTokenRejectsQueryToken(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?token=query-token", nil)
	if _, err := middleware.AuthToken(req, middleware.AuthCookieName); err == nil {
		t.Fatal("expected query token to be rejected")
	}
}

func TestAuthTokenPrefersSessionCookie(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: middleware.AuthCookieName, Value: "cookie-token"})
	req.Header.Set("Authorization", "Bearer header-token")
	token, err := middleware.AuthToken(req, middleware.AuthCookieName)
	if err != nil || token != "cookie-token" {
		t.Fatalf("expected cookie token, got %q err=%v", token, err)
	}
}

func TestClearSSEWriteDeadline(t *testing.T) {
	w := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder(), deadline: time.Now()}
	if err := middleware.ClearSSEWriteDeadline(w); err != nil {
		t.Fatalf("clear write deadline: %v", err)
	}
	if !w.called {
		t.Fatal("expected ResponseController to set the write deadline")
	}
	if !w.deadline.IsZero() {
		t.Fatalf("expected zero deadline, got %v", w.deadline)
	}
}

func TestClearedSSEDeadlineOutlivesServerWriteTimeout(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := middleware.ClearSSEWriteDeadline(w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		flusher := w.(http.Flusher)
		_, _ = io.WriteString(w, "data:first\n\n")
		flusher.Flush()
		time.Sleep(150 * time.Millisecond)
		_, _ = io.WriteString(w, "data:second\n\n")
	})
	server := httptest.NewUnstartedServer(handler)
	server.Config.WriteTimeout = 50 * time.Millisecond
	server.Start()
	defer server.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("open SSE response: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read SSE response: %v", err)
	}
	if !strings.Contains(string(body), "data:second") {
		t.Fatalf("SSE response ended at the server write timeout: %q", body)
	}
}

func TestAuthTokenRejectsMalformedAuthorizationHeader(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Basic abc")

	if _, err := middleware.AuthToken(req, middleware.AuthCookieName); err == nil {
		t.Fatal("expected malformed authorization header error")
	}
}

func TestWorkflowListReturnsUnavailableWhenStorageMissing(t *testing.T) {
	handler := workflowhttp.NewWorkFlow(nil)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/workflow/list", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, w.Code)
	}
}

func TestWorkflowDeleteRequiresID(t *testing.T) {
	handler := workflowhttp.NewWorkFlow(nil)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/workflow/delete", nil)
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected missing storage to be reported before id validation, got %d", w.Code)
	}
}

func TestLegacyAllowGoogleRouteIsRegistered(t *testing.T) {
	assets := fstest.MapFS{"ui/index.html": &fstest.MapFile{Data: []byte("ok")}}
	modified := map[string]time.Time{"/index.html": time.Now()}
	router := testRouter(t, fs.FS(assets), modified, "beanq", ui.Ui{})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/login/allowGoogle", nil)
	w := httptest.NewRecorder()

	router.Mux.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected registered route to report missing mongo with %d, got %d", http.StatusServiceUnavailable, w.Code)
	}
}

func TestStaticAssetCachingAndIsolation(t *testing.T) {
	modifiedAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	assets := fstest.MapFS{
		"ui/index.html":    &fstest.MapFile{Data: []byte("index")},
		"ui/app.js":        &fstest.MapFile{Data: []byte("console.log(1)")},
		"ui2/index.html":   &fstest.MapFile{Data: []byte("wrong root")},
		"other/index.html": &fstest.MapFile{Data: []byte("other")},
	}
	router := testRouter(t, fs.FS(assets), map[string]time.Time{
		"/index.html": modifiedAt,
		"/app.js":     modifiedAt,
	}, "beanq", ui.Ui{})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	router.Mux.ServeHTTP(res, req)
	if res.Code != http.StatusOK || res.Body.String() != "index" {
		t.Fatalf("unexpected index response: status=%d body=%q", res.Code, res.Body.String())
	}
	etag := res.Header().Get("ETag")
	if etag == "" || res.Header().Get("Last-Modified") != modifiedAt.Format(http.TimeFormat) {
		t.Fatalf("missing standard cache headers: %#v", res.Header())
	}
	if got := res.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	req.Header.Set("If-None-Match", etag)
	res = httptest.NewRecorder()
	router.Mux.ServeHTTP(res, req)
	if res.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match status = %d, want %d", res.Code, http.StatusNotModified)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ui2/index.html", nil)
	res = httptest.NewRecorder()
	router.Mux.ServeHTTP(res, req)
	if res.Code != http.StatusNotFound {
		t.Fatalf("ui2 path status = %d, want %d", res.Code, http.StatusNotFound)
	}
}

func TestConfiguredCookieLifecycle(t *testing.T) {
	cfg := security.Cookie{Name: "custom", Path: "/api", Domain: "example.org", Secure: new(true), HTTPOnly: new(false), SameSite: "none"}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.org/api", nil)
	for _, clear := range []bool{false, true} {
		res := httptest.NewRecorder()
		if clear {
			middleware.ClearAuthCookie(res, req, cfg)
		} else {
			middleware.SetAuthCookie(res, req, "session-token", time.Now().Add(time.Hour), cfg)
		}
		cookies := res.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatal("expected one session cookie")
		}
		cookie := cookies[0]
		if cookie.Name != cfg.Name || cookie.Domain != cfg.Domain || cookie.Path != cfg.Path || !cookie.Secure || cookie.HttpOnly || cookie.SameSite != http.SameSiteNoneMode {
			t.Fatal("incorrect cookie attributes")
		}
		if clear {
			if cookie.Value != "" || cookie.MaxAge != -1 || !cookie.Expires.Before(time.Now()) {
				t.Fatal("cookie not expired")
			}
			continue
		}
		req.AddCookie(cookie)
		req.Header.Set("Authorization", "Bearer fallback")
		token, err := middleware.AuthToken(req, cfg.Name)
		if err != nil || token != "session-token" || cookie.MaxAge <= 0 {
			t.Fatal("custom cookie was not used")
		}
	}
}

func TestConfiguredSecurityHeaders(t *testing.T) {
	cfg := security.HTTP{Header: security.Header{XSSProtection: "1; mode=block", ContentTypeNosniff: "nosniff", XFrameOptions: "DENY", HSTSMaxAge: new(0), ContentSecurityPolicy: "default-src 'none'", ReferrerPolicy: "no-referrer"}}
	cfg.ApplyDefaults()
	router := assemble(Dependencies{Assets: fstest.MapFS{"ui/index.html": &fstest.MapFile{Data: []byte("ok")}}, Modified: map[string]time.Time{"/index.html": time.Now()}, Security: cfg}, groups{}, nil, tokens.NewMemoryBackend())
	for _, path := range []string{"/", "/src/private.vue"} {
		res := httptest.NewRecorder()
		router.Mux.ServeHTTP(res, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.org"+path, nil))
		for name, want := range map[string]string{
			"X-XSS-Protection": "1; mode=block", "X-Content-Type-Options": "nosniff",
			"X-Frame-Options": "DENY", "Strict-Transport-Security": "max-age=0",
			"Content-Security-Policy": "default-src 'none'", "Referrer-Policy": "no-referrer",
		} {
			if got := res.Header().Get(name); got != want {
				t.Errorf("%s %s = %q, want %q", path, name, got, want)
			}
		}
	}
}
