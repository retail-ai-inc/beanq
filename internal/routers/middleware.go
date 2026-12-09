package routers

import (
	"context"
	"errors"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

const authCookieName = "beanq_session"

func Recover() Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					_ = debug.Stack()
					writeAPIError(w, http.StatusInternalServerError, berror.InternalServerErrorCode, "internal server error")
				}
			}()
			next(w, r)
		}
	}
}

func HeaderRule() Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval' https://www.google.com https://www.gstatic.com ; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://www.gstatic.com https://www.google.com; frame-src https://www.google.com https://recaptcha.google.com; connect-src 'self' https://www.google.com ;")
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			next(w, r)
		}
	}
}

func AuthSSE(x authorizationStore, ui ui.Ui, name string) Middleware {
	return authSSE(x, ui, name, 30*time.Second)
}

func authSSE(x authorizationStore, ui ui.Ui, name string, recheckInterval time.Duration) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "streaming unsupported", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")

			result, cancelr := response.Get()
			defer cancelr()

			token, err := authenticate(r, ui)
			if err != nil {
				writeSSEAuthError(w, flusher, result, name, berror.AuthExpireCode, err)
				return
			}
			actor, err := authorizeRequest(r, x, ui, token.UserName)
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
			if err := clearSSEWriteDeadline(w); err != nil && !errors.Is(err, http.ErrNotSupported) {
				writeSSEAuthError(w, flusher, result, name, berror.InternalServerErrorCode, err)
				return
			}

			if token.ExpiresAt == nil {
				writeSSEAuthError(w, flusher, result, name, berror.AuthExpireCode, errors.New("SSE requires a token expiration"))
				return
			}
			authRequest := r
			ctx, stop := watchSSEAuthorization(r.Context(), token.ExpiresAt.Time, recheckInterval, func(ctx context.Context) error {
				request := authRequest.WithContext(ctx)
				if _, err := authenticate(request, ui); err != nil {
					return err
				}
				_, err := authorizeRequest(request, x, ui, token.UserName)
				return err
			})
			defer stop()
			ctx = context.WithValue(ctx, principalKey{}, actor)
			ctx = context.WithValue(ctx, UserName, token.UserName)
			r = r.WithContext(context.WithValue(ctx, EventName{}, name))
			next(&sseAuthorizedWriter{ResponseWriter: w, ctx: ctx}, r)
			if errors.Is(context.Cause(ctx), errSSEAuthorization) {
				writeSSEAuthError(w, flusher, result, name, berror.AuthExpireCode, errors.New("session expired or permission revoked"))
			}
		}
	}
}

func clearSSEWriteDeadline(w http.ResponseWriter) error {
	return http.NewResponseController(w).SetWriteDeadline(time.Time{})
}

type contextKey struct{}

var UserName = &contextKey{}

func Auth(x authorizationStore, ui ui.Ui) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			result, cancelr := response.Get()
			defer cancelr()

			token, err := authenticate(r, ui)
			if err != nil {
				result.Code = berror.AuthExpireCode
				result.Msg = err.Error()
				_ = result.Json(w, http.StatusUnauthorized)
				return
			}
			actor, err := authorizeRequest(r, x, ui, token.UserName)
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
			ctx = context.WithValue(ctx, principalKey{}, actor)
			next(w, r.WithContext(ctx))
		}
	}
}

func authenticate(r *http.Request, ui ui.Ui) (*bjwt.Claim, error) {
	auth, err := authToken(r)
	if err != nil {
		return nil, err
	}
	token, err := bjwt.ParseHsToken(auth, []byte(ui.JwtKey))
	if err != nil {
		return nil, err
	}
	if token.UserName == "" {
		return nil, errors.New("missing token subject")
	}
	if token.UserName != ui.Root.UserName {
		if _, err := mail.ParseEmail(token.UserName); err != nil {
			return nil, err
		}
	}
	return token, nil
}

func authToken(r *http.Request) (string, error) {
	if cookie, err := r.Cookie(authCookieName); err == nil {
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

func auditOperation(r *http.Request, mgo authorizationStore, username string) error {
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

func requireMongo(mgo *bmongo.BMongo) Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if mgo == nil {
				writeAPIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
				return
			}
			next(w, r)
		}
	}
}

func setAuthCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: authCookieName, Value: token, Path: "/", Expires: expires, MaxAge: int(time.Until(expires).Seconds()), HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
}

func clearAuthCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: authCookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
}

func writeSSEAuthError(w http.ResponseWriter, flusher http.Flusher, result *response.Result, name, code string, err error) {
	result.Code = code
	result.Msg = err.Error()
	_ = result.EventMsg(w, name)
	flusher.Flush()
}
