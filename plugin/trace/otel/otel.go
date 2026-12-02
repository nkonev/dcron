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

func (i *otelTracing) spanStarter(ctx context.Context) (context.Context, dcron.Span) {
	ctx, sp := i.tracer.Start(ctx, i.spanName, i.opts...)
	return ctx, &otelSpan{sp: sp}
}

type otelSpan struct {
	sp trace.Span
}

func (s *otelSpan) SetTaskName(n string) {
	s.sp.SetAttributes(attribute.String(OtelDcronTaskName, n))
}

func (s *otelSpan) AddError(err error) {
	s.sp.RecordError(err)
}

func (s *otelSpan) End() {
	s.sp.End()
}
