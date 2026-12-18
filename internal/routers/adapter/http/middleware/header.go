package middleware

import (
	"net/http"
	"strconv"

	"github.com/retail-ai-inc/beanq/v4/helper/security"
)

func HeaderRule(cfg security.Header) Middleware {
	headers := map[string]string{
		"X-XSS-Protection":        cfg.XSSProtection,
		"X-Content-Type-Options":  cfg.ContentTypeNosniff,
		"Content-Security-Policy": cfg.ContentSecurityPolicy,
		"X-Frame-Options":         cfg.XFrameOptions,
		"Referrer-Policy":         cfg.ReferrerPolicy,
	}
	if cfg.HSTSMaxAge != nil {
		headers["Strict-Transport-Security"] = "max-age=" + strconv.Itoa(*cfg.HSTSMaxAge)
	}
	return func(next HandleFunc) HandleFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			for name, value := range headers {
				if value != "" {
					w.Header().Set(name, value)
				}
			}
			next(w, r)
		}
	}
}
