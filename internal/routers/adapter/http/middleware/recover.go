package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
)

func Recover() Middleware {
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					_ = debug.Stack()
					reply.APIError(w, http.StatusInternalServerError, berror.InternalServerErrorCode, "internal server error")
				}
			}()
			next(w, r)
		}
	}
}
