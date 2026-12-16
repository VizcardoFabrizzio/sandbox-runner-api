package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/domain/entity"
)

type Runner struct {
	maxOutputBytes int
}

func NewRunner(maxOutputBytes int) *Runner {
	return &Runner{maxOutputBytes: maxOutputBytes}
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

	command, args = withLimits(command, args, req)

	cmd := exec.CommandContext(runCtx, command, args...)
	cmd.Dir = dir
	cmd.Env = minimalEnv(dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 500 * time.Millisecond

	stdout := &limitedBuffer{max: r.maxOutputBytes}
	stderr := &limitedBuffer{max: r.maxOutputBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	start := time.Now()
	runErr := cmd.Run()
	duration := time.Since(start).Milliseconds()

	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	if errors.Is(runErr, exec.ErrWaitDelay) && runCtx.Err() == nil {
		runErr = nil
	}

	result := entity.Result{
		Stdout:     stdout.buf.String(),
		Stderr:     stderr.buf.String(),
		ExitCode:   0,
		DurationMS: duration,
		Truncated:  stdout.truncated || stderr.truncated,
	}

	if cmd.ProcessState != nil {
		usage, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
		if ok {
			result.CPUUserMS = rusageToMS(usage.Utime)
			result.CPUSysMS = rusageToMS(usage.Stime)
			result.MaxRSSKB = usage.Maxrss
		}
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

func minimalEnv(dir string) []string {
	allowed := []string{"PATH", "LANG", "LC_ALL", "GOROOT", "GOMODCACHE"}
	env := make([]string, 0, len(allowed)+4)

	for _, key := range allowed {
		value, ok := os.LookupEnv(key)
		if ok {
			env = append(env, key+"="+value)
		}
	}

	env = append(env, "HOME="+dir)
	env = append(env, "TMPDIR="+dir)

	if _, ok := os.LookupEnv("GOCACHE"); !ok {
		if realHome, ok := os.LookupEnv("HOME"); ok {
			env = append(env, "GOCACHE="+filepath.Join(realHome, ".cache", "go-build"))
		} else {
			env = append(env, "GOCACHE="+filepath.Join(dir, ".cache", "go-build"))
		}
	}

	return env
}

func withLimits(command string, args []string, req entity.ExecutionRequest) (string, []string) {
	cpuSeconds := (req.TimeoutMS + 999) / 1000
	if cpuSeconds < 1 {
		cpuSeconds = 1
	}

	memoryBytes := req.MemoryMB * 1024 * 1024
	if memoryBytes < 16*1024*1024 {
		memoryBytes = 16 * 1024 * 1024
	}

	prlimitArgs := []string{
		"--cpu=" + strconv.Itoa(cpuSeconds),
		"--fsize=67108864",
		"--nofile=64",
	}

	if command != "go" {
		prlimitArgs = append(prlimitArgs, "--as="+strconv.Itoa(memoryBytes))
	}

	prlimitArgs = append(prlimitArgs, "--", command)
	prlimitArgs = append(prlimitArgs, args...)

	return "prlimit", prlimitArgs
}

func rusageToMS(tv syscall.Timeval) int64 {
	return tv.Sec*1000 + int64(tv.Usec)/1000
}

type limitedBuffer struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.max <= 0 {
		return b.buf.Write(p)
	}

	remaining := b.max - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}

	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}

	return b.buf.Write(p)
}
