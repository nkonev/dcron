package dcron

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/robfig/cron/v3"
)

// JobMeta is a read only wrapper for innerJob.
type JobMeta interface {
	// Key returns the unique key of the job.
	Key() string
	// Spec returns the spec of the job.
	Spec() string
	// Statistics returns statistics info of the job.
	Statistics() Statistics
}

type spanStarter func(ctx context.Context) (context.Context, any)
type spanFinisher func(ctx context.Context, span any)

type OverlappingBehaviour int16

const (
	OverlappingBehaviourUnspecified OverlappingBehaviour = iota
	OverlappingBehaviourCancelOld
	OverlappingBehaviourKeepOldRunningSkipNew
)

type innerJob struct {
	cron          *Cron
	entryID       cron.EntryID
	entryGetter   entryGetter
	key           string
	spec          string
	deriveContext DeriveContext
	ctxBefore     BeforeContextFunc
	run           RunFunc
	ctxAfter      AfterContextFunc
	retryTimes    int
	retryInterval RetryInterval
	noLock        bool
	statistics    Statistics
	spanStarter   spanStarter
	spanFinisher  spanFinisher
	logger        Logger
	slogLogger    SlogLogger
	settings      any
	overlapping   OverlappingBehaviour
}

const (
	SlogKeyTaskName    = "dcron_task_name"
	SlogKeyAttempt     = "dcron_task_attempt"
	SlogKeyMaxAttempts = "dcron_task_max_attempts"
	SlogKeyError       = "dcron_task_error"
	SlogKeyDuration    = "dcron_sleep_duration"
)

// Key implements JobMeta.Key.
func (j *innerJob) Key() string {
	return j.key
}

// Spec implements JobMeta.Spec.
func (j *innerJob) Spec() string {
	return j.spec
}

// Statistics implements JobMeta.Statistics.
func (j *innerJob) Statistics() Statistics {
	return j.statistics
}

func (j *innerJob) Validate() error {
	if j.cron.lock != nil {
		err := j.cron.lock.Validate(j.settings, j.key)
		if err != nil {
			return fmt.Errorf("error validating lock settings: %w", err)
		}
	}
	return nil
}

func (j *innerJob) Run() {
	c := j.cron
	entry := j.entryGetter.Entry(j.entryID)
	planAt := entry.Prev
	nextAt := entry.Next
	key := j.key

	task := Task{
		Key:        key,
		Cron:       c,
		Job:        j,
		PlanAt:     planAt,
		TriedTimes: 0,
	}
	if j.statistics != nil {
		j.statistics.IncrementTotalTask()
	}

	parentCtx := c.context
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	var ctx context.Context = parentCtx

	switch j.overlapping {
	case OverlappingBehaviourCancelOld:
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(context.WithValue(parentCtx, keyContextTask, task), nextAt)
		defer cancel()
	case OverlappingBehaviourUnspecified:
		fallthrough
	case OverlappingBehaviourKeepOldRunningSkipNew:
		ctx = context.WithValue(parentCtx, keyContextTask, task)
	default:
		if j.logger != nil {
			j.logger.Errorf("unexpected OverlappingBehaviour value: %v: %v", task.Key, j.overlapping)
		}
		if j.slogLogger != nil {
			j.slogLogger.ErrorContext(ctx, "unexpected OverlappingBehaviour value", SlogKeyTaskName, task.Key, "value", j.overlapping)
		}
		return
	}

	if j.deriveContext != nil {
		ctx = j.deriveContext(ctx, task)
	}

	if j.ctxBefore != nil {
		if j.ctxBefore(ctx, task) {
			task.Skipped = true

			if j.statistics != nil {
				j.statistics.IncrementSkippedTask()
			}
		}
	}

	var span any
	if j.spanStarter != nil {
		ctx, span = j.spanStarter(ctx)
	}
	if j.spanFinisher != nil {
		defer j.spanFinisher(ctx, span)
	}

	if !task.Skipped {
		var lockValue any
		var lockTaken bool

		shouldUseLock := !j.noLock && j.cron.lock != nil

		shouldExec := func() bool {
			if !shouldUseLock {
				return true
			}

			lockTaken, lockValue, task.LockError = j.cron.lock.Lock(ctx, j.settings, task.Key, c.hostname)
			return lockTaken && task.LockError == nil
		}
		var needExec = shouldExec()
		if task.LockError != nil {
			if j.statistics != nil {
				j.statistics.IncrementFailedLock()
			}

			if j.logger != nil {
				j.logger.Errorf("an error occurred during acquiring %v lock: %v", task.Key, task.LockError)
			}
			if j.slogLogger != nil {
				j.slogLogger.ErrorContext(ctx, "an error occurred during acquiring lock", SlogKeyTaskName, task.Key, SlogKeyError, task.LockError)
			}
		} else if lockTaken {
			defer func() {
				unlockErr := j.cron.lock.Unlock(ctx, j.settings, task.Key, c.hostname, lockValue)

				if unlockErr != nil {
					if j.statistics != nil {
						j.statistics.IncrementFailedUnlock()
					}

					if j.logger != nil {
						j.logger.Errorf("an error occurred during releasing %v lock: %v", task.Key, unlockErr)
					}
					if j.slogLogger != nil {
						j.slogLogger.ErrorContext(ctx, "an error occurred during releasing lock", SlogKeyTaskName, task.Key, SlogKeyError, unlockErr)
					}
				}
			}()
		}

		if needExec {
			beginAt := time.Now()
			task.BeginAt = &beginAt

			for i := 0; i < j.retryTimes; i++ {
				oneBasedAtt := i + 1

				if j.logger != nil {
					j.logger.Infof("starting task %v: %v / %v", task.Key, oneBasedAtt, j.retryTimes)
				}
				if j.slogLogger != nil {
					j.slogLogger.InfoContext(ctx, "starting task", SlogKeyTaskName, task.Key, SlogKeyAttempt, oneBasedAtt, SlogKeyMaxAttempts, j.retryTimes)
				}

				task.Return = safeRun(ctx, j.run)

				if j.statistics != nil {
					j.statistics.IncrementTotalRun()
				}

				if i > 0 {
					if j.statistics != nil {
						j.statistics.IncrementRetriedRun()
					}
				}
				task.TriedTimes++
				if task.Return == nil {
					if j.statistics != nil {
						j.statistics.IncrementPassedRun()
					}

					if j.logger != nil {
						j.logger.Infof("task %v was finished successfully", task.Key)
					}
					if j.slogLogger != nil {
						j.slogLogger.InfoContext(ctx, "task was finished successfully", SlogKeyTaskName, task.Key)
					}

					break // prevents incrementing FailedRun
				} else {
					if j.statistics != nil {
						j.statistics.IncrementFailedRun()
					}

					if j.logger != nil {
						j.logger.Errorf("an error occurred during task %v execution: %v", task.Key, task.Return)
					}
					if j.slogLogger != nil {
						j.slogLogger.ErrorContext(ctx, "an error occurred during task execution", SlogKeyTaskName, task.Key, SlogKeyError, task.Return)
					}
				}
				if ctx.Err() != nil {
					if j.logger != nil {
						j.logger.Infof("context done with %v execution: %v", task.Key, ctx.Err())
					}
					if j.slogLogger != nil {
						j.slogLogger.InfoContext(ctx, "context done with", SlogKeyTaskName, task.Key, SlogKeyError, ctx.Err())
					}
					break
				}
				if j.retryInterval != nil {
					interval := j.retryInterval(task.TriedTimes)
					deadline, _ := ctx.Deadline()
					if -time.Since(deadline) < interval {
						break
					}
					if j.logger != nil {
						j.logger.Infof("sleeping % for task %v before retry", interval, task.Key)
					}
					if j.slogLogger != nil {
						j.slogLogger.InfoContext(ctx, "sleeping before retry", SlogKeyTaskName, task.Key, SlogKeyDuration, interval)
					}

					time.Sleep(interval)
				}
			}

			endAt := time.Now()
			task.EndAt = &endAt
		} else {
			task.Missed = true
			if j.statistics != nil {
				j.statistics.IncrementMissedTask()
			}

			reason := "lock is already taken"
			if task.LockError != nil {
				reason = "error during taking lock"
			}

			if j.logger != nil {
				j.logger.Infof("task %v was missed because of %s", task.Key, reason)
			}
			if j.slogLogger != nil {
				j.slogLogger.InfoContext(ctx, fmt.Sprintf("task was missed because of %s", reason), SlogKeyTaskName, task.Key)
			}
		}
	} else {
		if j.logger != nil {
			j.logger.Infof("task %v was skipped by beforeFunc", task.Key)
		}
		if j.slogLogger != nil {
			j.slogLogger.InfoContext(ctx, "task was skipped by beforeFunc", SlogKeyTaskName, task.Key)
		}
	}

	if j.ctxAfter != nil {
		j.ctxAfter(ctx, task)
	}

	if !task.Skipped && !task.Missed {
		if task.Return == nil {
			if j.statistics != nil {
				j.statistics.IncrementPassedTask()
			}
		} else {
			if j.statistics != nil {
				j.statistics.IncrementFailedTask()
			}
		}
	}
}

func safeRun(ctx context.Context, run RunFunc) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v: %s", r, debug.Stack())
		}
	}()
	return run(ctx)
}
