package docker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func TestDockerArgsPythonIsolation(t *testing.T) {
	req := entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('hi')",
		TimeoutMS: 1000,
		MemoryMB:  64,
	}

	args := dockerArgs("sr-test", "/tmp/code", req, "python:3.12-slim", []string{"python", "/code/main.py"})
	joined := strings.Join(args, " ")

	checks := []string{
		"run --rm",
		"--name sr-test",
		"--label sandbox-runner=1",
		"--network none",
		"--memory 64m",
		"--memory-swap 64m",
		"--cpus 0.5",
		"--pids-limit 64",
		"--read-only",
		"--cap-drop ALL",
		"--security-opt no-new-privileges",
		"--ulimit nofile=64:64",
		"--user 65534:65534",
		"--tmpfs /tmp:rw,noexec,nosuid,size=16m",
		"-v /tmp/code:/code:ro",
		"python:3.12-slim python /code/main.py",
	}

	for _, want := range checks {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected args to contain %q, got %q", want, joined)
		}
	}
}

func TestDockerArgsGoTmpfs(t *testing.T) {
	req := entity.ExecutionRequest{
		Language:  entity.LanguageGo,
		Code:      "package main",
		TimeoutMS: 5000,
		MemoryMB:  256,
	}

	args := dockerArgs("sr-go", "/tmp/go", req, "sandbox-go:1.27", []string{"sh", "-c", "cp -R /opt/gocache /tmp/go-cache && exec go run /code/main.go"})
	joined := strings.Join(args, " ")

	checks := []string{
		"--tmpfs /tmp:rw,exec,nosuid,size=128m",
		"GOCACHE=/tmp/go-cache",
		"GOMAXPROCS=2",
		"GOFLAGS=-p=2",
		"sandbox-go:1.27",
	}

	for _, want := range checks {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected args to contain %q, got %q", want, joined)
		}
	}
}

func TestCommandForLanguage(t *testing.T) {
	tests := []struct {
		language entity.Language
		file     string
		command  string
	}{
		{entity.LanguagePython, "main.py", "python"},
		{entity.LanguageBash, "main.sh", "bash"},
		{entity.LanguageGo, "main.go", "sh"},
	}

	for _, tt := range tests {
		file, cmd, err := commandForLanguage(tt.language)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tt.language, err)
		}
		if file != tt.file {
			t.Fatalf("%s: expected file %q, got %q", tt.language, tt.file, file)
		}
		if len(cmd) == 0 || cmd[0] != tt.command {
			t.Fatalf("%s: expected command %q, got %v", tt.language, tt.command, cmd)
		}
	}
}

func TestCommandForLanguageUnsupported(t *testing.T) {
	_, _, err := commandForLanguage(entity.Language("ruby"))
	if !errors.Is(err, entity.ErrUnsupportedLanguage) {
		t.Fatalf("expected ErrUnsupportedLanguage, got %v", err)
	}
}

func TestImageForLanguage(t *testing.T) {
	tests := map[entity.Language]string{
		entity.LanguagePython: "python:3.12-slim",
		entity.LanguageBash:   "bash:5.2.15",
		entity.LanguageGo:     "sandbox-go:1.27",
	}

	for language, want := range tests {
		if got := imageForLanguage(language); got != want {
			t.Fatalf("%s: expected image %q, got %q", language, want, got)
		}
	}
}

func TestRunUnsupportedLanguage(t *testing.T) {
	runner := NewRunner(1024)

	_, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.Language("ruby"),
		Code:      "puts 'hi'",
		TimeoutMS: 1000,
		MemoryMB:  64,
	})
	if !errors.Is(err, entity.ErrUnsupportedLanguage) {
		t.Fatalf("expected ErrUnsupportedLanguage, got %v", err)
	}
}
