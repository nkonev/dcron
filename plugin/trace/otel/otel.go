package otel

import (
	"context"

	"github.com/nkonev/dcron"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const OtelDcronTaskName = "dcron_task_name"

func WithTracing(tracer trace.Tracer, spanName string, opts ...trace.SpanStartOption) dcron.JobOption {
	ot := &otelTracing{
		tracer:   tracer,
		spanName: spanName,
		opts:     opts,
	}
	return dcron.WithTracing(ot.spanStarter)
}

type otelTracing struct {
	tracer   trace.Tracer
	spanName string
	opts     []trace.SpanStartOption
}

func (i *otelTracing) spanStarter(ctx context.Context, taskName string) (context.Context, dcron.Span) {
	ctx, sp := i.tracer.Start(ctx, i.spanName, i.opts...)
	sp.SetAttributes(attribute.String(OtelDcronTaskName, taskName))

	return ctx, &otelSpan{sp: sp}
}

type otelSpan struct {
	sp trace.Span
}

func (s *otelSpan) AddError(err error) {
	s.sp.RecordError(err)
}

func (s *otelSpan) End() {
	s.sp.End()
}
