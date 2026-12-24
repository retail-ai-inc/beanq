package ui

import (
	"strings"
	"testing"
	"time"
)

func validUI() Ui {
	cfg := Ui{JwtKey: strings.Repeat("k", 32), ExpiresAt: time.Hour}
	cfg.Root.UserName, cfg.Root.Password = "admin", "a-private-admin-password"
	return cfg
}
func TestRejectUnsafeUIConfiguration(t *testing.T) {
	for _, mutate := range []func(*Ui){
		func(c *Ui) { c.Root.UserName = "" }, func(c *Ui) { c.Root.Password = "" }, func(c *Ui) { c.Root.Password = "mysecretpass" },
		func(c *Ui) { c.JwtKey = "sfds234@#$@4242" }, func(c *Ui) { c.JwtKey = "" }, func(c *Ui) { c.ExpiresAt = 48 * time.Hour },
	} {
		cfg := validUI()
		mutate(&cfg)
		if err := cfg.Validate(); err == nil {
			t.Fatal("unsafe UI configuration accepted")
		}
	}
	if err := validUI().Validate(); err != nil {
		t.Fatal(err)
	}
}
