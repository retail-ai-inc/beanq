package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

const AuthCookieName = security.DefaultCookieName

func AuthSSE(x AuthorizationStore, ui ui.Ui, name, cookieName string, backend tokens.Backend) Middleware {
	return AuthSSEWithInterval(x, ui, name, cookieName, 30*time.Second, backend)
}

func AuthSSEWithInterval(x AuthorizationStore, ui ui.Ui, name, cookieName string, recheckInterval time.Duration, backend tokens.Backend) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "streaming unsupported", http.StatusInternalServerError)
				return
			}

			_ = sse.Prepare(w)

			result, cancelr := response.Get()
			defer cancelr()

			token, err := authenticate(r, ui, cookieName, backend)
			if err != nil {
				code := berror.AuthExpireCode
				if errors.Is(err, tokens.ErrSessionStorage) {
					code = berror.InternalServerErrorCode
				}
				writeSSEAuthError(w, flusher, result, name, code, err)
				return
			}
			actor, err := authorizeSession(r, x, ui, token)
			if err != nil {
				code := berror.AuthExpireCode
				if accessErrorStatus(err) == http.StatusServiceUnavailable {
					code = berror.InternalServerErrorCode
				}
				writeSSEAuthError(w, flusher, result, name, code, err)
				return
			}
			if err := auditOperation(r, x, token.UserName); err != nil {
				writeSSEAuthError(w, flusher, result, name, berror.InternalServerErrorCode, err)
				return
			}
			if err := ClearSSEWriteDeadline(w); err != nil && !errors.Is(err, http.ErrNotSupported) {
				writeSSEAuthError(w, flusher, result, name, berror.InternalServerErrorCode, err)
				return
			}

			if token.ExpiresAt == nil {
				writeSSEAuthError(w, flusher, result, name, berror.AuthExpireCode, errors.New("SSE requires a token expiration"))
				return
			}
			authRequest := r
			ctx, stop := WatchSSEAuthorization(r.Context(), token.ExpiresAt.Time, recheckInterval, func(ctx context.Context) error {
				request := authRequest.WithContext(ctx)
				if _, err := authenticate(request, ui, cookieName, backend); err != nil {
					return err
				}
				_, err := authorizeSession(request, x, ui, token)
				return err
			})
			defer stop()
			ctx = context.WithValue(ctx, PrincipalKey{}, actor)
			ctx = context.WithValue(ctx, UserName, token.UserName)
			r = r.WithContext(context.WithValue(ctx, sse.EventName{}, name))
			next(&SseAuthorizedWriter{ResponseWriter: w, Ctx: ctx}, r)
			if errors.Is(context.Cause(ctx), ErrSSEAuthorization) {
				writeSSEAuthError(w, flusher, result, name, berror.AuthExpireCode, errors.New("session expired or permission revoked"))
			}
		}
	}
}

func ClearSSEWriteDeadline(w http.ResponseWriter) error {
	return http.NewResponseController(w).SetWriteDeadline(time.Time{})
}

type contextKey struct{}

var UserName = &contextKey{}

func Auth(x AuthorizationStore, ui ui.Ui, cookieName string, backend tokens.Backend) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			result, cancelr := response.Get()
			defer cancelr()

			token, err := authenticate(r, ui, cookieName, backend)
			if err != nil {
				status := http.StatusUnauthorized
				result.Code = berror.AuthExpireCode
				if errors.Is(err, tokens.ErrSessionStorage) {
					status = http.StatusServiceUnavailable
					result.Code = berror.InternalServerErrorCode
				}
				result.Msg = err.Error()
				_ = result.Json(w, status)
				return
			}
			actor, err := authorizeSession(r, x, ui, token)
			if err != nil {
				result.Code = accessErrorCode(err)
				result.Msg = err.Error()
				_ = result.Json(w, accessErrorStatus(err))
				return
			}
			if err := auditOperation(r, x, token.UserName); err != nil {
				result.Code = berror.InternalServerErrorCode
				result.Msg = err.Error()
				_ = result.Json(w, http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), UserName, token.UserName)
			ctx = context.WithValue(ctx, PrincipalKey{}, actor)
			next(w, r.WithContext(ctx))
		}
	}
}

func authenticate(r *http.Request, ui ui.Ui, cookieName string, backend tokens.Backend) (*tokens.Session, error) {
	auth, err := AuthToken(r, cookieName)
	if err != nil {
		return nil, err
	}
	return tokens.NewManager(ui, backend).Authenticate(r.Context(), auth)
}

func AuthToken(r *http.Request, cookieName string) (string, error) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if token := strings.TrimSpace(cookie.Value); token != "" {
			return token, nil
		}
	}
	for _, header := range []string{"Authorization", "Beanq-Authorization"} {
		auth := strings.TrimSpace(r.Header.Get(header))
		if auth == "" {
			continue
		}
		fields := strings.Fields(auth)
		if len(fields) == 1 {
			return fields[0], nil
		}
		if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
			return fields[1], nil
		}
		return "", errors.New("invalid authorization header")
	}
	return "", errors.New("missing authorization token")
}

func auditOperation(r *http.Request, mgo AuthorizationStore, username string) error {
	if mgo == nil {
		return nil
	}
	return mgo.AddOptLog(r.Context(), map[string]any{
		"logType":  bstatus.Operation,
		"expireAt": time.Now(),
		"user":     username,
		"method":   r.Method,
		"uri":      r.URL.Path,
		"addTime":  time.Now(),
		"data":     nil,
	})
}

func RequireStorage(available bool) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !available {
				reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
				return
			}
			next(w, r)
		}
	}
}

func newAuthCookie(r *http.Request, cfg security.Cookie) *http.Cookie {
	secure := r.TLS != nil
	if cfg.Secure != nil {
		secure = *cfg.Secure
	}
	sameSite := http.SameSiteStrictMode
	switch cfg.SameSite {
	case "lax":
		sameSite = http.SameSiteLaxMode
	case "none":
		sameSite = http.SameSiteNoneMode
	case "default":
		sameSite = http.SameSiteDefaultMode
	}
	return &http.Cookie{
		Name: cfg.Name, Path: cfg.Path, Domain: cfg.Domain,
		HttpOnly: cfg.HTTPOnly == nil || *cfg.HTTPOnly, Secure: secure, SameSite: sameSite,
	}
}

func SetAuthCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time, cfg security.Cookie) {
	cookie := newAuthCookie(r, cfg)
	cookie.Value = token
	cookie.Expires = expires
	cookie.MaxAge = int(time.Until(expires).Seconds())
	http.SetCookie(w, cookie)
}

func ClearAuthCookie(w http.ResponseWriter, r *http.Request, cfg security.Cookie) {
	cookie := newAuthCookie(r, cfg)
	cookie.MaxAge = -1
	cookie.Expires = time.Unix(1, 0)
	http.SetCookie(w, cookie)
}

func writeSSEAuthError(w http.ResponseWriter, flusher http.Flusher, result *response.Result, name, code string, err error) {
	result.Code = code
	result.Msg = err.Error()
	_ = result.EventMsg(w, name)
	flusher.Flush()
}

func authorizeSession(r *http.Request, store AuthorizationStore, cfg ui.Ui, session *tokens.Session) (*Principal, error) {
	actor, err := authorizeRequest(r, store, cfg, session.UserName)
	if err != nil {
		return nil, err
	}
	if actor.Root {
		if session.Subject.Source != tokens.SourceRoot {
			return nil, &authorizationError{http.StatusUnauthorized, "invalid root session"}
		}
	} else if actor.AccountID != session.Subject.AccountID || actor.CredentialVersion == "" || actor.CredentialVersion != session.Subject.Version {
		return nil, &authorizationError{http.StatusUnauthorized, "account credentials have changed"}
	}
	return actor, nil
}
