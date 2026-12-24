package ui

import (
	"errors"
	"strings"
	"time"
)

func (cfg *Ui) ApplyDefaults() {
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.ExpiresAt == 0 {
		cfg.ExpiresAt = 2 * time.Hour
	}
}

// Validate also runs when ServeHTTP is invoked explicitly with ui.on=false.
func (cfg Ui) Validate() error {
	if strings.TrimSpace(cfg.Root.UserName) == "" {
		return errors.New("ui.root.username is required")
	}
	if len(cfg.Root.Password) < 12 || cfg.Root.Password == "mysecretpass" || strings.Contains(strings.ToLower(cfg.Root.Password), "change-me") {
		return errors.New("ui.root.password must be a deployment-specific password of at least 12 bytes")
	}
	if len(cfg.JwtKey) < 32 || strings.TrimSpace(cfg.JwtKey) == "" || strings.Contains(strings.ToLower(cfg.JwtKey), "change-me") {
		return errors.New("ui.jwtKey must be a deployment-specific secret of at least 32 bytes")
	}
	if cfg.ExpiresAt < time.Second || cfg.ExpiresAt > 24*time.Hour {
		return errors.New("ui.expiresAt must be between 1s and 24h")
	}
	return nil
}
