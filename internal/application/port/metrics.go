package port

import "time"

type Metrics interface {
	ObserveHTTPRequest(method, route string, status int, duration time.Duration)
	RateLimited()
	ConcurrencyRejected()
	ExecutionStarted()
	ExecutionFinished(language, status string, durationMS int64, truncated bool)
	RunnerError()
	PersistenceError()
}
