package prometheus

import (
	"github.com/nkonev/dcron"
	prom "github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type PrometheusStatistics struct {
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

type prometheusStatisticsConfig struct {
	registerer prom.Registerer
}

type PrometheusOption func(rl *prometheusStatisticsConfig)

// WithRegisterer sets the Registerer interface.
func WithRegisterer(reg prom.Registerer) PrometheusOption {
	return func(rl *prometheusStatisticsConfig) {
		rl.registerer = reg
	}
}

const PrometheusLabelTaskName = "dcron_task_name"

func NewPrometheusStatistics(options ...PrometheusOption) *PrometheusStatistics {
	var cfg = new(prometheusStatisticsConfig)

	for _, option := range options {
		option(cfg)
	}

	if cfg.registerer == nil {
		cfg.registerer = prom.DefaultRegisterer
	}

	labelNames := []string{PrometheusLabelTaskName}

	st := &PrometheusStatistics{
		totalTask: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_total_task",
			Help: "Total count of tasks processed",
		}, labelNames),
		passedTask: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_passed_task",
			Help: "Number of tasks successfully executed",
		}, labelNames),
		failedTask: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_failed_task",
			Help: "Number of tasks that failed during execution due to errors",
		}, labelNames),
		skippedTask: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_skipped_task",
			Help: "Number of tasks skipped due to BeforeFunc returning true",
		}, labelNames),
		missedTask: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_missed_task",
			Help: "Number of tasks executed by other instances",
		}, labelNames),
		failedLock: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_failed_lock",
			Help: "Total of locks that failed due to errors",
		}, labelNames),
		failedUnlock: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_failed_unlock",
			Help: "Total of unlocks that failed due to errors",
		}, labelNames),
		totalRun: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_total_run",
			Help: "Total count of execution runs",
		}, labelNames),
		passedRun: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_passed_run",
			Help: "Number of successfully executed runs",
		}, labelNames),
		failedRun: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_failed_run",
			Help: "Number of runs that have failed due to errors",
		}, labelNames),
		retriedRun: promauto.With(cfg.registerer).NewCounterVec(prom.CounterOpts{
			Name: "dcron_retried_run",
			Help: "Number of runs that encountered errors and were subsequently retried",
		}, labelNames),
	}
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
