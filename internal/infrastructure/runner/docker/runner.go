package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/runner/outbuf"
)

type Runner struct {
	maxOutputBytes int
}

func NewRunner(maxOutputBytes int) *Runner {
	return &Runner{maxOutputBytes: maxOutputBytes}
}

func (r *Runner) Run(ctx context.Context, req entity.ExecutionRequest) (entity.Result, error) {
	name := "sr-" + uuid.NewString()

	dir, err := os.MkdirTemp("", "sandbox-docker-*")
	if err != nil {
		return entity.Result{}, fmt.Errorf("create temp dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	// #nosec G302
	if err := os.Chmod(dir, 0o755); err != nil {
		return entity.Result{}, fmt.Errorf("chmod temp dir: %w", err)
	}

	fileName, cmd, err := commandForLanguage(req.Language)
	if err != nil {
		return entity.Result{}, err
	}

	filePath := filepath.Join(dir, fileName)
	// #nosec G306
	if err := os.WriteFile(filePath, []byte(req.Code), 0o644); err != nil {
		return entity.Result{}, fmt.Errorf("write code file: %w", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, time.Duration(req.TimeoutMS)*time.Millisecond)
	defer cancel()

	args := dockerArgs(name, dir, req, imageForLanguage(req.Language), cmd)

	// #nosec G204
	dockerCmd := exec.CommandContext(runCtx, "docker", args...)
	dockerCmd.Cancel = func() error {
		return killContainer(name)
	}
	dockerCmd.WaitDelay = 3 * time.Second

	stdout := outbuf.NewLimited(r.maxOutputBytes)
	stderr := outbuf.NewLimited(r.maxOutputBytes)
	dockerCmd.Stdout = stdout
	dockerCmd.Stderr = stderr

	defer func() {
		_ = removeContainer(name)
	}()

	start := time.Now()
	runErr := dockerCmd.Run()
	duration := time.Since(start).Milliseconds()

	result := entity.Result{
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		ExitCode:   0,
		DurationMS: duration,
		Truncated:  stdout.Truncated() || stderr.Truncated(),
	}

	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		result.Status = entity.StatusTimeout
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	if runErr == nil {
		result.Status = entity.StatusCompleted
		return result, nil
	}

	if errors.Is(runErr, exec.ErrNotFound) {
		return entity.Result{}, fmt.Errorf("%w: docker command not found", entity.ErrRunnerUnavailable)
	}

	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		result.Status = entity.StatusFailed
		result.ExitCode = exitErr.ExitCode()

		if result.ExitCode == 125 {
			return entity.Result{}, fmt.Errorf("%w: %s", entity.ErrRunnerUnavailable, stderr.String())
		}

		return result, nil
	}

	return entity.Result{}, fmt.Errorf("run docker: %w", runErr)
}

func commandForLanguage(language entity.Language) (string, []string, error) {
	switch language {
	case entity.LanguagePython:
		return "main.py", []string{"python", "/code/main.py"}, nil
	case entity.LanguageBash:
		return "main.sh", []string{"bash", "/code/main.sh"}, nil
	case entity.LanguageGo:
		return "main.go", []string{"sh", "-c", "cp -R /opt/gocache /tmp/go-cache && exec go run /code/main.go"}, nil
	default:
		return "", nil, entity.ErrUnsupportedLanguage
	}
}

func imageForLanguage(language entity.Language) string {
	switch language {
	case entity.LanguagePython:
		return "python:3.12-slim"
	case entity.LanguageBash:
		return "bash:5.2.15"
	case entity.LanguageGo:
		return "sandbox-go:1.27"
	default:
		return ""
	}
}

func dockerArgs(name, dir string, req entity.ExecutionRequest, image string, cmd []string) []string {
	args := []string{
		"run", "--rm",
		"--name", name,
		"--label", "sandbox-runner=1",
		"--network", "none",
		"--memory", strconv.Itoa(req.MemoryMB) + "m",
		"--memory-swap", strconv.Itoa(req.MemoryMB) + "m",
		"--cpus", "0.5",
		"--pids-limit", "64",
		"--read-only",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--ulimit", "nofile=64:64",
		"--user", "65534:65534",
	}

	if req.Language == entity.LanguageGo {
		args = append(args,
			"--tmpfs", "/tmp:rw,exec,nosuid,size=128m",
			"--env", "HOME=/tmp",
			"--env", "GOCACHE=/tmp/go-cache",
			"--env", "GOMAXPROCS=2",
			"--env", "GOFLAGS=-p=2",
		)
	} else {
		args = append(args, "--tmpfs", "/tmp:rw,noexec,nosuid,size=16m")
	}

	args = append(args, "-v", dir+":/code:ro", image)
	args = append(args, cmd...)

	return args
}

func killContainer(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// #nosec G204
	return exec.CommandContext(ctx, "docker", "kill", name).Run()
}

func removeContainer(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// #nosec G204
	return exec.CommandContext(ctx, "docker", "rm", "-f", name).Run()
}
