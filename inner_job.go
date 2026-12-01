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
}

type Span interface {
	SetTaskName(string)
	AddError(error)
	End()
}

type spanStarter func(ctx context.Context) (context.Context, Span)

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
	spanStarter   spanStarter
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

func (j *innerJob) Validate() error {
	if j.cron.lock != nil {
		err := j.cron.lock.Validate(j.settings, j.key)
		if err != nil {
			return fmt.Errorf("error validating lock settings: %w", err)
		}
	}

	if j.cron.statistics != nil {
		err := j.cron.statistics.Validate(j.key)
		if err != nil {
			return fmt.Errorf("error validating statistics: %w", err)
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
	if c.statistics != nil {
		c.statistics.IncrementTotalTask(task.Key)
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

			if c.statistics != nil {
				c.statistics.IncrementSkippedTask(task.Key)
			}
		}
	}

	var span Span
	if j.spanStarter != nil {
		ctx, span = j.spanStarter(ctx)

		span.SetTaskName(task.Key)

		defer span.End()
	}

	if !task.Skipped {
		var lockInstance any
		var lockTaken bool

		shouldUseLock := !j.noLock && j.cron.lock != nil

		shouldExec := func() bool {
			if !shouldUseLock {
				return true
			}

			lockTaken, lockInstance, task.LockError = j.cron.lock.Lock(ctx, j.settings, task.Key, c.hostname)
			return lockTaken && task.LockError == nil
		}
		var needExec = shouldExec()
		if task.LockError != nil {
			if c.statistics != nil {
				c.statistics.IncrementFailedLock(task.Key)
			}
			if span != nil {
				span.AddError(fmt.Errorf("an error occurred during acquiring %v lock: %w", task.Key, task.LockError))
			}

			if j.logger != nil {
				j.logger.Errorf("an error occurred during acquiring %v lock: %v", task.Key, task.LockError)
			}
			if j.slogLogger != nil {
				j.slogLogger.ErrorContext(ctx, "an error occurred during acquiring lock", SlogKeyTaskName, task.Key, SlogKeyError, task.LockError)
			}
		} else if lockTaken {
			defer func() {
				unlockErr := j.cron.lock.Unlock(ctx, j.settings, task.Key, c.hostname, lockInstance)

				if unlockErr != nil {
					if c.statistics != nil {
						c.statistics.IncrementFailedUnlock(task.Key)
					}

					if span != nil {
						span.AddError(fmt.Errorf("an error occurred during releasing %v lock: %w", task.Key, unlockErr))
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

				if c.statistics != nil {
					c.statistics.IncrementTotalRun(task.Key)
				}

				if i > 0 {
					if c.statistics != nil {
						c.statistics.IncrementRetriedRun(task.Key)
					}
				}
				task.TriedTimes++
				if task.Return == nil {
					if c.statistics != nil {
						c.statistics.IncrementPassedRun(task.Key)
					}

					if j.logger != nil {
						j.logger.Infof("task %v was finished successfully", task.Key)
					}
					if j.slogLogger != nil {
						j.slogLogger.InfoContext(ctx, "task was finished successfully", SlogKeyTaskName, task.Key)
					}

					break // prevents incrementing FailedRun
				} else {
					if c.statistics != nil {
						c.statistics.IncrementFailedRun(task.Key)
					}

					if span != nil {
						span.AddError(fmt.Errorf("an error occurred during task %v execution: %w", task.Key, task.Return))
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
			if c.statistics != nil {
				c.statistics.IncrementMissedTask(task.Key)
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
			if c.statistics != nil {
				c.statistics.IncrementPassedTask(task.Key)
			}
		} else {
			if c.statistics != nil {
				c.statistics.IncrementFailedTask(task.Key)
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
