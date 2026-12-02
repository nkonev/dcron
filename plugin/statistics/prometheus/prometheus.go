package prometheus

import (
	"github.com/nkonev/dcron"
	prom "github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type PrometheusStatistics struct {
	PrometheusStatisticsNameConfig

	registerer prom.Registerer

	totalTask    *prom.CounterVec
	passedTask   *prom.CounterVec
	failedTask   *prom.CounterVec
	skippedTask  *prom.CounterVec
	missedTask   *prom.CounterVec
	failedLock   *prom.CounterVec
	failedUnlock *prom.CounterVec
	totalRun     *prom.CounterVec
	passedRun    *prom.CounterVec
	failedRun    *prom.CounterVec
	retriedRun   *prom.CounterVec
}

func WithPrometheusStatistics(options ...PrometheusOption) dcron.CronOption {
	return dcron.WithStatistics(NewPrometheusStatistics(options...))
}

type PrometheusStatisticsNameConfig struct {
	totalTaskName    string
	passedTaskName   string
	failedTaskName   string
	skippedTaskName  string
	missedTaskName   string
	failedLockName   string
	failedUnlockName string
	totalRunName     string
	passedRunName    string
	failedRunName    string
	retriedRunName   string
}

type PrometheusOption func(rl *PrometheusStatistics)

// WithRegisterer sets the Registerer interface.
func WithRegisterer(reg prom.Registerer) PrometheusOption {
	return func(rl *PrometheusStatistics) {
		rl.registerer = reg
	}
}

// WithNameConfig sets names. In case muntiple cron instances it makes possible to register theis metrics.
func WithNameConfig(p PrometheusStatisticsNameConfig) PrometheusOption {
	return func(rl *PrometheusStatistics) {
		rl.PrometheusStatisticsNameConfig = p
	}
}

const PrometheusLabelTaskName = "task_name"

func (cfg *PrometheusStatistics) setDefaultNamesIfNeed() {
	if cfg.totalTaskName == "" {
		cfg.totalTaskName = "dcron_total_task"
	}

	if cfg.passedTaskName == "" {
		cfg.passedTaskName = "dcron_passed_task"
	}

	if cfg.failedTaskName == "" {
		cfg.failedTaskName = "dcron_failed_task"
	}

	if cfg.skippedTaskName == "" {
		cfg.skippedTaskName = "dcron_skipped_task"
	}

	if cfg.missedTaskName == "" {
		cfg.missedTaskName = "dcron_missed_task"
	}

	if cfg.failedLockName == "" {
		cfg.failedLockName = "dcron_failed_lock"
	}

	if cfg.failedUnlockName == "" {
		cfg.failedUnlockName = "dcron_failed_unlock"
	}

	if cfg.totalRunName == "" {
		cfg.totalRunName = "dcron_total_run"
	}

	if cfg.passedRunName == "" {
		cfg.passedRunName = "dcron_passed_run"
	}

	if cfg.failedRunName == "" {
		cfg.failedRunName = "dcron_failed_run"
	}

	if cfg.retriedRunName == "" {
		cfg.retriedRunName = "dcron_retried_run"
	}
}

func NewPrometheusStatistics(options ...PrometheusOption) *PrometheusStatistics {
	var st = new(PrometheusStatistics)

	for _, option := range options {
		option(st)
	}

	if st.registerer == nil {
		st.registerer = prom.DefaultRegisterer
	}

	st.setDefaultNamesIfNeed()

	labelNames := []string{PrometheusLabelTaskName}

	st.totalTask = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.totalTaskName,
		Help: "Total count of tasks processed",
	}, labelNames)
	st.passedTask = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.passedTaskName,
		Help: "Number of tasks successfully executed",
	}, labelNames)
	st.failedTask = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.failedTaskName,
		Help: "Number of tasks that failed during execution due to errors",
	}, labelNames)
	st.skippedTask = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.skippedTaskName,
		Help: "Number of tasks skipped due to BeforeFunc returning true",
	}, labelNames)
	st.missedTask = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.missedTaskName,
		Help: "Number of tasks executed by other instances",
	}, labelNames)
	st.failedLock = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.failedLockName,
		Help: "Total of locks that failed due to errors",
	}, labelNames)
	st.failedUnlock = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.failedUnlockName,
		Help: "Total of unlocks that failed due to errors",
	}, labelNames)
	st.totalRun = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.totalRunName,
		Help: "Total count of execution runs",
	}, labelNames)
	st.passedRun = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.passedRunName,
		Help: "Number of successfully executed runs",
	}, labelNames)
	st.failedRun = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.failedRunName,
		Help: "Number of runs that have failed due to errors",
	}, labelNames)
	st.retriedRun = promauto.With(st.registerer).NewCounterVec(prom.CounterOpts{
		Name: st.retriedRunName,
		Help: "Number of runs that encountered errors and were subsequently retried",
	}, labelNames)

	return st
}

func (r *PrometheusStatistics) IncrementTotalTask(taskName string) {
	r.totalTask.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementPassedTask(taskName string) {
	r.passedTask.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementFailedTask(taskName string) {
	r.failedTask.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementSkippedTask(taskName string) {
	r.skippedTask.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementMissedTask(taskName string) {
	r.missedTask.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementFailedLock(taskName string) {
	r.failedLock.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementFailedUnlock(taskName string) {
	r.failedUnlock.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementTotalRun(taskName string) {
	r.totalRun.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementPassedRun(taskName string) {
	r.passedRun.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementFailedRun(taskName string) {
	r.failedRun.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
func (r *PrometheusStatistics) IncrementRetriedRun(taskName string) {
	r.retriedRun.With(prom.Labels{PrometheusLabelTaskName: taskName}).Inc()
}
