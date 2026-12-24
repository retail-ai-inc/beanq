package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/googleAuth"
	"github.com/retail-ai-inc/beanq/v4/helper/grecaptcha"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/client/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type NodeReader interface{ NodeID(context.Context) string }

type Login struct {
	nodes    NodeReader
	gateway  identity.LoginGateway
	ui       ui.Ui
	cookie   security.Cookie
	sessions *tokens.Manager
	oauth    func(*capture.Config) (googleAuth.Provider, error)
}

func NewLogin(nodes NodeReader, gateway identity.LoginGateway, ui ui.Ui, cookie security.Cookie, sessions *tokens.Manager) *Login {
	return &Login{nodes: nodes, gateway: gateway, ui: ui, cookie: cookie, sessions: sessions, oauth: func(cfg *capture.Config) (googleAuth.Provider, error) {
		return googleAuth.New(cfg.Google.ClientId, cfg.Google.ClientSecret, cfg.Google.CallBackUrl)
	}}
}

func (t *Login) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username       string `json:"username"`
		Password       string `json:"password"`
		ExpiredDays    int64  `json:"expiredDays"`
		RecaptchaToken string `json:"recaptchaToken"`
	}
	if err := request.DecodeJSON(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}
	username := input.Username
	password := input.Password
	if !allowCredentialAttempt(w, r, t.sessions, username) {
		return
	}

	if err := t.verifyFraudDefense(r, input.RecaptchaToken); err != nil {
		result, cancel := response.Get()
		defer cancel()
		result.Code = berror.UnauthorizedCode
		result.Msg = err.Error()
		_ = result.Json(w, http.StatusUnauthorized)
		return
	}

	result, cancel := response.Get()
	defer cancel()

	roles := []int{}
	subject := t.sessions.RootSubject()
	// check Email
	if username != t.ui.Root.UserName {
		if _, err := mail.ParseEmail(username); err != nil {
			result.Code = berror.MissParameterCode
			result.Msg = err.Error()
			_ = result.Json(w, http.StatusBadRequest)
			return
		}
	}

	if username == t.ui.Root.UserName {
		// The configured root identity must never be authenticated by a database account.
		if username == "" || t.ui.Root.Password == "" || subtle.ConstantTimeCompare([]byte(password), []byte(t.ui.Root.Password)) != 1 {
			result.Code = berror.AuthExpireCode
			result.Msg = "Incorrect username or password"
			_ = result.Json(w, http.StatusUnauthorized)
			return
		}
	} else {
		if t.gateway == nil {
			result.Code = berror.InternalServerErrorCode
			result.Msg = "mongo is not configured"
			_ = result.Json(w, http.StatusServiceUnavailable)
			return
		}
		var err error
		account, checkErr := t.gateway.CheckUser(r.Context(), username, password)
		err = checkErr
		if err == nil && account == nil {
			err = errors.New("invalid account")
		}
		if err == nil {
			roles = account.Permissions
			subject = tokens.Subject{UserName: username, AccountID: account.AccountID, Version: account.CredentialVersion, Source: tokens.SourceLocal}
		}
		if err != nil {
			result.Code = berror.AuthExpireCode
			result.Msg = "Incorrect username or password"
			_ = result.Json(w, http.StatusUnauthorized)
			return
		}
	}
	expiresAt := t.ui.ExpiresAt
	if input.ExpiredDays > 0 && input.ExpiredDays <= 30 {
		if requested := time.Duration(input.ExpiredDays) * 24 * time.Hour; requested < expiresAt {
			expiresAt = requested
		}
	}

	token, expires, err := t.sessions.Issue(r.Context(), subject, expiresAt)
	if err != nil {
		result.Code = berror.InternalServerErrorCode
		result.Msg = err.Error()
		_ = result.Json(w, http.StatusInternalServerError)
		return
	}

	nodeId := t.nodes.NodeID(r.Context())

	middleware.SetAuthCookie(w, r, token, expires, t.cookie)
	result.Data = map[string]any{"account": username, "roles": roles, "nodeId": nodeId, "isRoot": username == t.ui.Root.UserName}
	_ = result.Json(w, http.StatusOK)
}

func (t *Login) Logout(w http.ResponseWriter, r *http.Request) {
	if token, err := middleware.AuthToken(r, t.cookie.Name); err == nil {
		if err := t.sessions.Revoke(r.Context(), token); err != nil && !errors.Is(err, tokens.ErrSession) {
			reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "unable to revoke session")
			return
		}
	}
	middleware.ClearAuthCookie(w, r, t.cookie)
	result, release := response.Get()
	defer release()
	_ = result.Json(w, http.StatusOK)
}

func (t *Login) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	if t.gateway == nil {
		reply.ReturnHtml(w, "mongo is not configured")
		return
	}

	config, err := t.gateway.ConfigInfo(r.Context())
	if err != nil {
		reply.ReturnHtml(w, err.Error())
		return
	}

	gAuth, err := t.oauth(config)
	if err != nil {
		reply.ReturnHtml(w, err.Error())
		return
	}

	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		reply.ReturnHtml(w, "unable to start authentication")
		return
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)
	http.SetCookie(w, &http.Cookie{Name: "beanq_oauth_state", Value: state, Path: GoogleOAuthCookiePath(config.Google.CallBackUrl), MaxAge: 300, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode})
	url := gAuth.AuthCodeUrl(state)
	w.Header().Set("Content-Type", "text/html;charset=UTF-8")
	w.Header().Set("Location", url)
	w.WriteHeader(http.StatusTemporaryRedirect)
}

func (t *Login) GoogleCallBack(w http.ResponseWriter, r *http.Request) {
	res, cancel := response.Get()
	defer cancel()
	if t.gateway == nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = "mongo is not configured"
		_ = res.Json(w, http.StatusServiceUnavailable)
		return
	}

	query := r.URL.Query()
	code := query.Get("code")
	stateCookie, cookieErr := r.Cookie("beanq_oauth_state")
	if cookieErr != nil || stateCookie.Value == "" || query.Get("state") != stateCookie.Value {
		res.Code = berror.AuthExpireCode
		res.Msg = "invalid OAuth state"
		_ = res.Json(w, http.StatusUnauthorized)
		return
	}

	config, err := t.gateway.ConfigInfo(r.Context())
	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = err.Error()
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{Name: "beanq_oauth_state", Path: GoogleOAuthCookiePath(config.Google.CallBackUrl), MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode})

	auth, err := t.oauth(config)
	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = err.Error()
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}
	oauthCtx, stopOAuth := context.WithTimeout(r.Context(), 10*time.Second)
	defer stopOAuth()
	token, err := auth.Exchange(oauthCtx, code)

	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = err.Error()
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}

	userInfo, err := auth.ResponseContext(oauthCtx, token.AccessToken)
	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = err.Error()
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}
	if !userInfo.VerifiedEmail || userInfo.Id == "" || userInfo.Email == t.ui.Root.UserName {
		res.Code = berror.AuthExpireCode
		res.Msg = "unable to verify Google account"
		_ = res.Json(w, http.StatusUnauthorized)
		return
	}

	account, err := t.gateway.CheckGoogleUser(r.Context(), userInfo.Email, userInfo.Id)

	if err != nil || account == nil {
		res.Code = berror.AuthExpireCode
		res.Msg = "unable to verify Google account"
		_ = res.Json(w, http.StatusUnauthorized)
		return
	}

	jwtToken, expires, err := t.sessions.Issue(r.Context(), tokens.Subject{UserName: userInfo.Email, AccountID: account.AccountID, Version: account.CredentialVersion, Source: tokens.SourceGoogle}, t.ui.ExpiresAt)
	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = err.Error()
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}
	middleware.SetAuthCookie(w, r, jwtToken, expires, t.cookie)
	callbackURL, err := url.Parse(config.Google.CallBackUrl)
	if err != nil || callbackURL.Scheme == "" || callbackURL.Host == "" {
		res.Code = berror.InternalServerErrorCode
		res.Msg = "invalid configured Google callback URL"
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}
	redirectURL := GoogleLoginRedirect(callbackURL)

	w.Header().Set("Content-Type", "text/html;charset=UTF-8")
	w.Header().Set("Location", redirectURL)
	w.WriteHeader(http.StatusFound)
}

func (t *Login) LoginAllowGoogle(w http.ResponseWriter, r *http.Request) {
	res, cancel := response.Get()
	defer cancel()
	if t.gateway == nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = "mongo is not configured"
		_ = res.Json(w, http.StatusServiceUnavailable)
		return
	}

	config, err := t.gateway.ConfigInfo(r.Context())

	if err != nil {
		res.Code = berror.InternalServerErrorCode
		res.Msg = "unable to load login configuration"
		_ = res.Json(w, http.StatusInternalServerError)
		return
	}
	res.Data = publicLoginConfig(config)
	_ = res.Json(w, http.StatusOK)
}

func (t *Login) TestNotify(w http.ResponseWriter, r *http.Request) {
	result, cancel := response.Get()
	defer cancel()

	var data = struct {
		SMTP     capture.SMTP     `json:"smtp"`
		SendGrid capture.SendGrid `json:"sendGrid"`
		Tools    []capture.Then   `json:"tools"`
		Slack    capture.Slack    `json:"slack"`
	}{}

	defer r.Body.Close()

	if err := request.DecodeJSONBody(w, r, &data, false); err != nil {
		reply.BadRequest(w, err)
		return
	}

	capture.System.When(&capture.Config{
		Email: capture.Email{
			SMTP:     data.SMTP,
			SendGrid: data.SendGrid,
		},
		Slack: data.Slack,
		Rule: capture.Rule{
			When: []capture.When{{Key: string(capture.System), Value: string(capture.System)}},
			If:   nil,
			Then: data.Tools,
		},
	}).Then(errors.New("test"))

	_ = result.Json(w, http.StatusOK)
}

func (t *Login) verifyFraudDefense(r *http.Request, token string) error {
	if t.gateway == nil {
		return nil
	}
	config, err := t.gateway.ConfigInfo(r.Context())
	if err != nil {
		return err
	}
	if config == nil || !config.GoogleReCAPTCHA.Active {
		return nil
	}
	if strings.TrimSpace(token) == "" {
		token = r.Header.Get("X-Recaptcha-Token")
	}
	return grecaptcha.VerifyLogin(r.Context(), grecaptcha.Config{
		Active:       config.GoogleReCAPTCHA.Active,
		ProjectId:    config.GoogleReCAPTCHA.ProjectId,
		SiteKey:      config.GoogleReCAPTCHA.SiteKey,
		APIKey:       config.GoogleReCAPTCHA.ApiKey,
		HTTPReferrer: requestOrigin(r),
	}, token, r.UserAgent(), requestIP(r), nil)
}

func requestIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if i := strings.Index(xff, ","); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func requestOrigin(r *http.Request) string {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return origin
	}
	if referer := strings.TrimSpace(r.Header.Get("Referer")); referer != "" {
		return referer
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if host := strings.TrimSpace(r.Host); host != "" {
		return scheme + "://" + host
	}
	return ""
}

// googleOAuthCookiePath uses the browser-visible path, including any proxy prefix.
func GoogleOAuthCookiePath(callback string) string {
	parsed, err := url.Parse(callback)
	if err != nil || parsed.Path == "" {
		return "/api/v1/auth/google/callback"
	}
	return parsed.Path
}

func GoogleLoginRedirect(callback *url.URL) string {
	target := *callback
	target.Path = strings.TrimSuffix(target.Path, "/api/v1/auth/google/callback") + "/"
	target.RawPath = ""
	target.RawQuery = ""
	target.ForceQuery = false
	target.Fragment = "/login?authenticated=1"
	target.RawFragment = ""
	return target.String()
}
