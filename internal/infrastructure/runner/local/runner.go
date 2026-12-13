package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type Runner struct{}

func NewRunner() *Runner {
	return &Runner{}
}

func (r *Runner) Run(ctx context.Context, req entity.ExecutionRequest) (entity.Result, error) {
	dir, err := os.MkdirTemp("", "sandbox-run-*")
	if err != nil {
		return entity.Result{}, fmt.Errorf("create temp dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	fileName, command, args, err := commandForLanguage(req.Language)
	if err != nil {
		return entity.Result{}, err
	}

	filePath := filepath.Join(dir, fileName)
	if err := os.WriteFile(filePath, []byte(req.Code), 0600); err != nil {
		return entity.Result{}, fmt.Errorf("write code file: %w", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, time.Duration(req.TimeoutMS)*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(runCtx, command, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 2 * time.Second

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	runErr := cmd.Run()
	duration := time.Since(start).Milliseconds()

	result := entity.Result{
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		ExitCode:   0,
		DurationMS: duration,
	}

	if runErr == nil {
		result.Status = entity.StatusCompleted
		return result, nil
	}

	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		result.Status = entity.StatusTimeout
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	}

	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		result.Status = entity.StatusFailed
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}

	return entity.Result{}, fmt.Errorf("run command: %w", runErr)
}

func commandForLanguage(language entity.Language) (string, string, []string, error) {
	switch language {
	case entity.LanguagePython:
		return "main.py", "python3", []string{"main.py"}, nil
	case entity.LanguageBash:
		return "main.sh", "bash", []string{"main.sh"}, nil
	case entity.LanguageGo:
		return "main.go", "go", []string{"run", "main.go"}, nil
	default:
		return "", "", nil, entity.ErrUnsupportedLanguage
	}
}
