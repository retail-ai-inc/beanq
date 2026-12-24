package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateDistinctCredentialsAndNoOverwrite(t *testing.T) {
	name := filepath.Join(t.TempDir(), ".env")
	if err := writeEnvironment(name); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("private file: %v %v", info, err)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	secrets := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		key, value, _ := strings.Cut(line, "=")
		if strings.Contains(key, "PASSWORD") || strings.HasSuffix(key, "JWT_KEY") {
			if len(value) != 64 || secrets[value] {
				t.Fatalf("invalid or reused secret for %s", key)
			}
			secrets[value] = true
		}
	}
	if len(secrets) != 5 {
		t.Fatal("missing secrets")
	}
	if err := writeEnvironment(name); !os.IsExist(err) {
		t.Fatalf("overwrote credentials: %v", err)
	}
	after, err := os.ReadFile(name)
	if err != nil || string(after) != string(data) {
		t.Fatal("existing credentials changed")
	}
}
