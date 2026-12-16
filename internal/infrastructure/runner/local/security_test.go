package local

import (
	"context"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

func TestRunBashTimeout(t *testing.T) {
	runner := NewRunner(1024)

	start := time.Now()
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "while true; do :; done",
		TimeoutMS: 200,
		MemoryMB:  64,
	})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusTimeout {
		t.Fatalf("expected status %q, got %q", entity.StatusTimeout, result.Status)
	}
	if !result.TimedOut {
		t.Fatal("expected timedOut to be true")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("expected timeout to stop quickly, took %v", elapsed)
	}
}

func TestRunKillsOrphanProcess(t *testing.T) {
	runner := NewRunner(1024)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "sleep 100 & echo $!; echo done",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}

	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected pid and output, got %q", result.Stdout)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		t.Fatalf("parse pid: %v (stdout: %q)", err, result.Stdout)
	}

	time.Sleep(200 * time.Millisecond)

	err = syscall.Kill(pid, 0)
	if err == nil {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Fatalf("expected child process %d to be killed", pid)
	}
}

func TestRunOutputFloodTruncated(t *testing.T) {
	runner := NewRunner(64)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "print('x' * 200000)",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}
	if !result.Truncated {
		t.Fatal("expected truncated to be true")
	}
	if len(result.Stdout) > 64 {
		t.Fatalf("expected stdout to be limited, got %d bytes", len(result.Stdout))
	}
}

func TestRunEnvDoesNotLeakSecrets(t *testing.T) {
	t.Setenv("DB_PASSWORD", "super-secret-password")

	runner := NewRunner(4096)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguageBash,
		Code:      "env",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != entity.StatusCompleted {
		t.Fatalf("expected status %q, got %q (stderr: %s)", entity.StatusCompleted, result.Status, result.Stderr)
	}

	if strings.Contains(result.Stdout, "super-secret-password") {
		t.Fatal("expected secret to not leak in env output")
	}
	if strings.Contains(result.Stdout, "DB_PASSWORD=") {
		t.Fatal("expected DB_PASSWORD to not be present")
	}
	if !strings.Contains(result.Stdout, "PATH=") {
		t.Fatal("expected PATH to be present")
	}
}

func TestRunForkBombDoesNotHang(t *testing.T) {
	runner := NewRunner(4096)

	code := `import os, time
count = 0
children = []
for i in range(50):
    try:
        pid = os.fork()
    except OSError:
        continue
    if pid == 0:
        time.sleep(2)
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

	start := time.Now()
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      code,
		TimeoutMS: 3000,
		MemoryMB:  64,
	})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("expected runner to return quickly, took %v", elapsed)
	}
	if result.Status != entity.StatusCompleted && result.Status != entity.StatusFailed {
		t.Fatalf("expected completed or failed, got %s (stderr: %s)", result.Status, result.Stderr)
	}
}

func TestRunMemoryBombIsLimited(t *testing.T) {
	runner := NewRunner(1024)

	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "x = 'a' * (256 * 1024 * 1024)\nprint(len(x))",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status == entity.StatusCompleted {
		t.Fatalf("expected memory limit to stop execution, got completed")
	}
}

func TestRunDoesNotExposeHostSecretByDefaultEnv(t *testing.T) {
	secret := "top-secret-value"
	if err := os.Setenv("SANDBOX_TEST_SECRET", secret); err != nil {
		t.Fatalf("set env: %v", err)
	}
	defer func() {
		_ = os.Unsetenv("SANDBOX_TEST_SECRET")
	}()

	runner := NewRunner(4096)
	result, err := runner.Run(context.Background(), entity.ExecutionRequest{
		Language:  entity.LanguagePython,
		Code:      "import os\nprint(os.getenv('SANDBOX_TEST_SECRET', 'missing'))",
		TimeoutMS: 2000,
		MemoryMB:  64,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(result.Stdout) != "missing" {
		t.Fatalf("expected secret to be missing, got %q", result.Stdout)
	}
}
