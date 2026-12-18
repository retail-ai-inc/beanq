package security

import (
	"errors"
	"net/http"
	"strings"
)

const DefaultCookieName = "beanq_session"

const defaultCSP = "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval' https://www.google.com https://www.gstatic.com ; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://www.gstatic.com https://www.google.com; frame-src https://www.google.com https://recaptcha.google.com; connect-src 'self' https://www.google.com ;"

func (cfg Security) Clone() Security {
	header, cookie := &cfg.HTTP.Header, &cfg.HTTP.Cookie
	if header.HSTSMaxAge != nil {
		header.HSTSMaxAge = new(*header.HSTSMaxAge)
	}
	if cookie.HTTPOnly != nil {
		cookie.HTTPOnly = new(*cookie.HTTPOnly)
	}
	if cookie.Secure != nil {
		cookie.Secure = new(*cookie.Secure)
	}
	return cfg
}

func (cfg *Security) ApplyDefaults() {
	cfg.HTTP.ApplyDefaults()
}

func (cfg *HTTP) ApplyDefaults() {
	header, cookie := &cfg.Header, &cfg.Cookie
	if header.ContentTypeNosniff == "" {
		header.ContentTypeNosniff = "nosniff"
	}
	if header.XFrameOptions == "" {
		header.XFrameOptions = "SAMEORIGIN"
	}
	if header.ContentSecurityPolicy == "" {
		header.ContentSecurityPolicy = defaultCSP
	}
	if header.ReferrerPolicy == "" {
		header.ReferrerPolicy = "strict-origin-when-cross-origin"
	}
	if cookie.Name == "" {
		cookie.Name = DefaultCookieName
	}
	if cookie.Path == "" {
		cookie.Path = "/"
	}
	if cookie.HTTPOnly == nil {
		cookie.HTTPOnly = new(true)
	}
	cookie.SameSite = strings.ToLower(cookie.SameSite)
	if cookie.SameSite == "" {
		cookie.SameSite = "strict"
	}
}

func (cfg Security) Validate() error {
	header, cookie := cfg.HTTP.Header, cfg.HTTP.Cookie
	if header.HSTSMaxAge != nil && *header.HSTSMaxAge < 0 {
		return errors.New("security.http.header.hstsMaxAge must not be negative")
	}
	for _, value := range []string{header.XSSProtection, header.ContentTypeNosniff, header.XFrameOptions, header.ContentSecurityPolicy, header.ReferrerPolicy} {
		if strings.ContainsAny(value, "\r\n") {
			return errors.New("security.http.header values must not contain line breaks")
		}
	}
	if cookie.Name != "" && (&http.Cookie{Name: cookie.Name}).Valid() != nil {
		return errors.New("security.http.cookie.name is invalid")
	}
	switch strings.ToLower(cookie.SameSite) {
	case "", "strict", "lax", "default":
	case "none":
		if cookie.Secure == nil || !*cookie.Secure {
			return errors.New("security.http.cookie.sameSite=none requires secure=true")
		}
	default:
		return errors.New("security.http.cookie.sameSite must be strict, lax, none or default")
	}
	return nil
}
