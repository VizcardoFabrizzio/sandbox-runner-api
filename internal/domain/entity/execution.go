package entity

import "time"

type Status string

const (
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusTimeout   Status = "timeout"
)

type ExecutionRequest struct {
	Language  Language
	Code      string
	TimeoutMS int
	MemoryMB  int
}

type Result struct {
	ID         string
	Status     Status
	Stdout     string
	Stderr     string
	ExitCode   int
	DurationMS int64
	CPUUserMS  int64
	CPUSysMS   int64
	MaxRSSKB   int64
	TimedOut   bool
	Truncated  bool
}

type Execution struct {
	ID         string
	Language   Language
	Status     Status
	ExitCode   int
	DurationMS int64
	CPUUserMS  int64
	CPUSysMS   int64
	MaxRSSKB   int64
	CodeSHA256 string
	Truncated  bool
	CreatedAt  time.Time
}
