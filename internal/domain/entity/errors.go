package entity

import "errors"

var (
	ErrUnsupportedLanguage = errors.New("unsupported language")
	ErrEmptyCode           = errors.New("empty code")
	ErrCodeTooLarge        = errors.New("code exceeds the maximum size")
	ErrExecutionNotFound   = errors.New("execution not found")
	ErrRunnerUnavailable   = errors.New("runner unavailable")
)
