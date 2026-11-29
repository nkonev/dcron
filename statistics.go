package dcron

type Statistics interface {
	IncrementTotalTask(taskName string)
	IncrementPassedTask(taskName string)
	IncrementFailedTask(taskName string)
	IncrementSkippedTask(taskName string)
	IncrementMissedTask(taskName string)
	IncrementFailedLock(taskName string)
	IncrementFailedUnlock(taskName string)
	IncrementTotalRun(taskName string)
	IncrementPassedRun(taskName string)
	IncrementFailedRun(taskName string)
	IncrementRetriedRun(taskName string)
}
