//go:build integration

package docker

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func requireDocker(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		t.Skipf("docker is not available: %v", err)
	}
}

func assertNoContainers(t *testing.T) {
	t.Helper()

	out, err := exec.Command("docker", "ps", "-a",
		"--filter", "label=sandbox-runner=1",
		"--format", "{{.Names}}").Output()
	if err != nil {
		t.Fatalf("list containers: %v", err)
	}

	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("expected no sandbox containers, got %q", string(out))
	}
}

func TestIntegrationPythonSuccess(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('hello')",
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout hello, got %q", result.Stdout)
	}
	if result.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", result.ExitCode)
	}

	assertNoContainers(t)
}

func TestIntegrationBashSuccess(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "echo hello",
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout hello, got %q", result.Stdout)
	}
}

func TestIntegrationGoSuccess(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageGo,
		Code:      "package main\nimport \"fmt\"\nfunc main(){ fmt.Print(\"hello\") }",
		TimeoutMS: 5000,
		MemoryMB:  128,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if strings.TrimSpace(result.Stdout) != "hello" {
		t.Fatalf("expected stdout hello, got %q", result.Stdout)
	}
}

func TestIntegrationTimeout(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	start := time.Now()
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "while True: pass",
		TimeoutMS: 500,
		MemoryMB:  64,
	})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusTimeout {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusTimeout, result.Status, result.Stderr)
	}
	if !result.TimedOut {
		t.Fatal("expected timedOut to be true")
	}
	if elapsed > 10*time.Second {
		t.Fatalf("expected container to stop quickly, took %v", elapsed)
	}

	assertNoContainers(t)
}

func TestIntegrationNetworkDisabled(t *testing.T) {
	requireDocker(t)

	code := `import socket
try:
    socket.create_connection(("1.1.1.1", 80), timeout=2)
    print("network-ok")
except OSError:
    print("network-blocked")
`

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      code,
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result.Stdout, "network-ok") {
		t.Fatal("expected network to be disabled")
	}
	if !strings.Contains(result.Stdout, "network-blocked") {
		t.Fatalf("expected network-blocked, got stdout %q stderr %q", result.Stdout, result.Stderr)
	}
}

func TestIntegrationReadOnlyRoot(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "touch /blocked && echo written",
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status == entity.StatusCompleted {
		t.Fatalf("expected write to / to fail, got completed (stdout: %s)", result.Stdout)
	}
	if strings.Contains(result.Stdout, "written") {
		t.Fatalf("expected no write, got %q", result.Stdout)
	}
}

func TestIntegrationTmpWritable(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "echo hi > /tmp/ok && cat /tmp/ok",
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if strings.TrimSpace(result.Stdout) != "hi" {
		t.Fatalf("expected stdout hi, got %q", result.Stdout)
	}
}

func TestIntegrationPIDLimit(t *testing.T) {
	requireDocker(t)

	code := `import os, time
count = 0
children = []
for i in range(200):
    try:
        pid = os.fork()
    except OSError:
        break
    if pid == 0:
        time.sleep(3)
        os._exit(0)
    children.append(pid)
    count += 1
print(count)
for pid in children:
    try:
        os.kill(pid, 9)
    except OSError:
        pass
`

	runner := NewRunner(1024)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      code,
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	first := strings.TrimSpace(strings.Split(strings.TrimSpace(result.Stdout), "\n")[0])
	count, convErr := strconv.Atoi(first)
	if convErr != nil {
		t.Fatalf("parse fork count: %v (stdout: %q stderr: %q)", convErr, result.Stdout, result.Stderr)
	}
	if count >= 200 {
		t.Fatalf("expected pid limit to stop the fork bomb, got %d", count)
	}
}

func TestIntegrationOutputTruncated(t *testing.T) {
	requireDocker(t)

	runner := NewRunner(64)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('x' * 200000)",
		TimeoutMS: 5000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Truncated {
		t.Fatal("expected truncated to be true")
	}
	if len(result.Stdout) > 64 {
		t.Fatalf("expected stdout to be limited, got %d bytes", len(result.Stdout))
	}
}
