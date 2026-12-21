package local

import (
	"os"
	"strings"
	"testing"
)

func TestMinimalEnvUsesConfiguredGoCache(t *testing.T) {
	t.Setenv("GOCACHE", "/home/app/.cache/go-build")
	t.Setenv("SANDBOX_TEST_SECRET", "top-secret-value")

	env := minimalEnv(t.TempDir())

	if !hasEnv(env, "GOCACHE=/home/app/.cache/go-build") {
		t.Fatalf("expected configured GOCACHE, got %v", env)
	}
	if hasEnvPrefix(env, "SANDBOX_TEST_SECRET=") {
		t.Fatalf("expected secret to be absent, got %v", env)
	}
}

func TestMinimalEnvFallsBackToHomeGoCache(t *testing.T) {
	t.Setenv("GOCACHE", "")
	if err := os.Unsetenv("GOCACHE"); err != nil {
		t.Fatalf("unset GOCACHE: %v", err)
	}
	t.Setenv("HOME", "/home/app")

	env := minimalEnv(t.TempDir())

	if !hasEnv(env, "GOCACHE=/home/app/.cache/go-build") {
		t.Fatalf("expected home GOCACHE, got %v", env)
	}
}

func hasEnv(env []string, want string) bool {
	for _, entry := range env {
		if entry == want {
			return true
		}
	}
	return false
}

func hasEnvPrefix(env []string, prefix string) bool {
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return true
		}
	}
	return false
}
