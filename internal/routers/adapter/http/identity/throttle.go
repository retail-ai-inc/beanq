package identity

import (
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

func allowCredentialAttempt(w http.ResponseWriter, r *http.Request, manager *tokens.Manager, account string) bool {
	// Forwarded headers are not trusted for enforcement: clients may supply them.
	source, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		source = r.RemoteAddr
	}
	for _, budget := range []struct {
		key    string
		limit  int
		window time.Duration
	}{
		{"source:" + source, 30, 5 * time.Minute},
		{"account:" + strings.ToLower(strings.TrimSpace(account)), 10, 15 * time.Minute},
	} {
		if manager == nil || manager.Backend == nil {
			reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "authentication storage is unavailable")
			return false
		}
		allowed, err := manager.Backend.Allow(r.Context(), budget.key, budget.limit, budget.window)
		if err != nil {
			reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "authentication storage is unavailable")
			return false
		}
		if !allowed {
			w.Header().Set("Retry-After", "900")
			reply.APIError(w, http.StatusTooManyRequests, berror.UnauthorizedCode, "too many authentication attempts; try again later")
			return false
		}
	}
	return true
}
