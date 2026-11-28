package dcron

import "sync/atomic"

type Statistics interface {
	IncrementTotalTask()
	IncrementPassedTask()
	IncrementFailedTask()
	IncrementSkippedTask()
	IncrementMissedTask()
	IncrementFailedLock()
	IncrementFailedUnlock()
	IncrementTotalRun()
	IncrementPassedRun()
	IncrementFailedRun()
	IncrementRetriedRun()
}

// Statistics records statistics info for a cron or a job.
type InMemoryStatistics struct {
	// Tasks are regular task instance at the certain time
	TotalTask    int64 // Total count of tasks processed
	PassedTask   int64 // Number of tasks successfully executed
	FailedTask   int64 // Number of tasks that failed during execution due to errors
	SkippedTask  int64 // Number of tasks skipped due to BeforeFunc returning true
	MissedTask   int64 // Number of tasks executed by other instances
	FailedLock   int64
	FailedUnlock int64

	// Runs are runs (which can be a retry) of the task
	TotalRun   int64 // Total count of execution runs
	PassedRun  int64 // Number of successfully executed runs
	FailedRun  int64 // Number of runs that have failed due to errors
	RetriedRun int64 // Number of runs that encountered errors and were subsequently retried
}

func (r *InMemoryStatistics) IncrementTotalTask() {
	atomic.AddInt64(&r.TotalTask, 1)
}
func (r *InMemoryStatistics) IncrementPassedTask() {
	atomic.AddInt64(&r.PassedTask, 1)
}
func (r *InMemoryStatistics) IncrementFailedTask() {
	atomic.AddInt64(&r.FailedTask, 1)
}
func (r *InMemoryStatistics) IncrementSkippedTask() {
	atomic.AddInt64(&r.SkippedTask, 1)
}
func (r *InMemoryStatistics) IncrementMissedTask() {
	atomic.AddInt64(&r.MissedTask, 1)
}
func (r *InMemoryStatistics) IncrementFailedLock() {
	atomic.AddInt64(&r.FailedLock, 1)
}
func (r *InMemoryStatistics) IncrementFailedUnlock() {
	atomic.AddInt64(&r.FailedUnlock, 1)
}
func (r *InMemoryStatistics) IncrementTotalRun() {
	atomic.AddInt64(&r.TotalRun, 1)
}
func (r *InMemoryStatistics) IncrementPassedRun() {
	atomic.AddInt64(&r.PassedRun, 1)
}
func (r *InMemoryStatistics) IncrementFailedRun() {
	atomic.AddInt64(&r.FailedRun, 1)
}
func (r *InMemoryStatistics) IncrementRetriedRun() {
	atomic.AddInt64(&r.RetriedRun, 1)
}
