package dcron

import (
	"context"
	"time"
)

// JobOption represents a modification to the default behavior of a Job.
type JobOption func(job *innerJob)

// BeforeContextFunc represents the function could be called before Run with the given Task.
type BeforeContextFunc func(ctx context.Context, task Task) (skip bool)

// RunFunc represents the function could be called by a cron.
type RunFunc func(ctx context.Context) error

// AfterContextFunc represents the function could be called after Run with the given Task.
type AfterContextFunc func(ctx context.Context, task Task)

// RetryInterval indicates how long should delay before retrying when run failed `triedTimes` times.
type RetryInterval func(triedTimes int) time.Duration

// DeriveContext indicates how to derive a new context from the job's base context and the current Task.
type DeriveContext func(ctx context.Context, task Task) context.Context

// WithBeforeContextFunc specifies what to do before Run with the given Task.
func WithBeforeContextFunc(before BeforeContextFunc) JobOption {
	return func(job *innerJob) {
		job.ctxBefore = before
	}
}

// WithAfterContextFunc specifies what to do after Run with the given Task.
func WithAfterContextFunc(after AfterContextFunc) JobOption {
	return func(job *innerJob) {
		job.ctxAfter = after
	}
}

// WithRetryTimes specifies max times to retry,
// retryTimes will be set as 1 if it is less than 1.
func WithRetryTimes(retryTimes int) JobOption {
	return func(job *innerJob) {
		job.retryTimes = retryTimes
	}
}

// WithRetryInterval indicates how long should delay before retrying when run failed `triedTimes` times.
func WithRetryInterval(retryInterval RetryInterval) JobOption {
	return func(job *innerJob) {
		job.retryInterval = retryInterval
	}
}

// WithNoLock means the job will run at multiple cron instances,
// even though the cron has Lock.
func WithNoLock() JobOption {
	return func(job *innerJob) {
		job.noLock = true
	}
}

// WithTracing specifies context modifier. It can be adding a span.
func WithTracing(ss spanStarter, sf spanFinisher) JobOption {
	return func(job *innerJob) {
		job.spanStarter = ss
		job.spanFinisher = sf
	}
}

// WithJobLog sets the classis logger interface.
func WithJobLog(logger Logger) JobOption {
	return func(job *innerJob) {
		job.logger = logger
	}
}

// WithJobSLog sets the structured logger interface.
func WithJobSLog(logger SlogLogger) JobOption {
	return func(job *innerJob) {
		job.slogLogger = logger
	}
}

// WithJobSettings sets the settings.
func WithJobSettings(settings any) JobOption {
	return func(job *innerJob) {
		job.settings = settings
	}
}

// WithDeriveContext specifies how to derive a new context for the entire job execution, including
// before/after hooks, Run, and retry logic. The returned context must derive from the provided ctx
// to preserve the deadline, cancellation signal, and the embedded Task value (accessible via TaskFromContext).
// Returning a detached context (e.g., context.Background()) will break deadline enforcement and retry timeout logic.
func WithDeriveContext(deriveContext DeriveContext) JobOption {
	return func(job *innerJob) {
		job.deriveContext = deriveContext
	}
}

// WithOverlappingBehaviour specifies what to do if old tick is still run while new one arrives.
func WithOverlappingBehaviour(beh OverlappingBehaviour) JobOption {
	return func(job *innerJob) {
		job.overlapping = beh
	}
}

// WithStatistics specifies statistics implementation.
func WithStatistics(s Statistics) JobOption {
	return func(job *innerJob) {
		job.statistics = s
	}
}

// WithInMemoryStatistics specifies InMemoryStatistics statistics implementation.
func WithInMemoryStatistics() JobOption {
	return func(job *innerJob) {
		job.statistics = &InMemoryStatistics{}
	}
}
