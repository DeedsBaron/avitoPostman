package tracingapi

// This file contains a wrapper over tracingapi.Tracer that implements opentracing.Tracer methods.
// It's necessary to provide backward compatibility for services that initialize one of tracers,
// but also they use libraries that depend on the other tracer.
//
// Hopefully, we will get rid of this file when almost all repositories fully migrate to tracingapi.

import (
	"github.com/opentracing/opentracing-go"
	opentracinglog "github.com/opentracing/opentracing-go/log"
	"go.avito.ru/gl/tracingapi/log"
)

// otSpanOptionsApplier applies opentracing options to tracingapi context.
type otSpanOptionsApplier struct {
	opts []opentracing.StartSpanOption
}

func (a *otSpanOptionsApplier) Apply(this *StartSpanOptions) {
	if this == nil || len(a.opts) == 0 {
		return
	}

	// Cloning options to apply opentracing options.
	refs := make([]opentracing.SpanReference, len(this.References))
	for i, r := range this.References {
		refs[i] = opentracing.SpanReference{
			Type:              opentracing.SpanReferenceType(r.Type),
			ReferencedContext: r.ReferencedContext,
		}
	}
	clone := opentracing.StartSpanOptions{
		References: refs,
		StartTime:  this.StartTime,
		Tags:       this.Tags,
	}

	// Applying opentracing options to the copy.
	for _, o := range a.opts {
		o.Apply(&clone)
	}

	// Migrating options back to the original options struct.
	this.StartTime = clone.StartTime
	this.Tags = clone.Tags
	this.References = make([]SpanReference, len(clone.References))
	for i, r := range clone.References {
		this.References[i] = SpanReference{
			Type:              SpanReferenceType(r.Type),
			ReferencedContext: r.ReferencedContext,
		}
	}
}

type opentracingSpan struct {
	this Span
}

var _ opentracing.Span = &opentracingSpan{}

func (o *opentracingSpan) Finish() {
	o.this.Finish()
}

func (o opentracingSpan) logFields(other []opentracinglog.Field) []log.Field {
	fields := make([]log.Field, len(other))
	for j, f := range other {
		fields[j] = log.Object(f.Key(), f.Value())
	}

	return fields
}

func (o *opentracingSpan) FinishWithOptions(opts opentracing.FinishOptions) {
	records := make([]LogRecord, len(opts.LogRecords))
	for i, r := range opts.LogRecords {
		records[i] = LogRecord{
			Timestamp: r.Timestamp,
			Fields:    o.logFields(r.Fields),
		}
	}

	logData := make([]LogData, len(opts.BulkLogData))
	for i, d := range opts.BulkLogData {
		logData[i] = LogData(d)
	}

	o.this.FinishWithOptions(FinishOptions{
		FinishTime:  opts.FinishTime,
		LogRecords:  records,
		BulkLogData: logData,
	})
}

func (o *opentracingSpan) Context() opentracing.SpanContext {
	return o.this.Context()
}

func (o *opentracingSpan) SetOperationName(operationName string) opentracing.Span {
	return &opentracingSpan{this: o.this.SetOperationName(operationName)}
}

func (o *opentracingSpan) SetTag(key string, value interface{}) opentracing.Span {
	return &opentracingSpan{this: o.this.SetTag(key, value)}
}

func (o *opentracingSpan) LogFields(fields ...opentracinglog.Field) {
	o.this.LogFields(o.logFields(fields)...)
}

func (o *opentracingSpan) LogKV(alternatingKeyValues ...interface{}) {
	o.this.LogKV(alternatingKeyValues)
}

func (o *opentracingSpan) SetBaggageItem(restrictedKey, value string) opentracing.Span {
	return &opentracingSpan{this: o.this.SetBaggageItem(restrictedKey, value)}
}

func (o *opentracingSpan) BaggageItem(restrictedKey string) string {
	return o.this.BaggageItem(restrictedKey)
}

func (o *opentracingSpan) Tracer() opentracing.Tracer {
	return newOpentracingTracer(o.this.Tracer())
}

func (o *opentracingSpan) LogEvent(event string) {
	o.this.LogEvent(event)
}

func (o *opentracingSpan) LogEventWithPayload(event string, payload interface{}) {
	o.this.LogEventWithPayload(event, payload)
}

func (o *opentracingSpan) Log(data opentracing.LogData) {
	o.this.Log(LogData(data))
}

// opentracingTracer wraps tracingapi Tracer implementation and implements opentracing-compatible
// interface.
type opentracingTracer struct {
	this Tracer
}

var _ opentracing.Tracer = &opentracingTracer{}

func newOpentracingTracer(tracer Tracer) opentracing.Tracer {
	return &opentracingTracer{this: tracer}
}

func (t *opentracingTracer) StartSpan(operationName string, opts ...opentracing.StartSpanOption) opentracing.Span {
	var cOpts []StartSpanOption
	if len(opts) > 0 {
		cOpts = []StartSpanOption{
			&otSpanOptionsApplier{opts: opts},
		}
	}

	span := t.this.StartSpan(operationName, cOpts...)

	return &opentracingSpan{this: span}
}

func (t *opentracingTracer) Inject(sm opentracing.SpanContext, format interface{}, carrier interface{}) error {
	typed, ok := format.(opentracing.BuiltinFormat)
	if ok {
		format = BuiltinFormat(typed)
	}

	return t.this.Inject(sm, format, carrier)
}

func (t *opentracingTracer) Extract(format interface{}, carrier interface{}) (opentracing.SpanContext, error) {
	typed, ok := format.(opentracing.BuiltinFormat)
	if ok {
		format = BuiltinFormat(typed)
	}

	return t.this.Extract(format, carrier)
}

// =================================================================================================
// =================================================================================================

// thisSpan wraps opentracing.Span and provides compatible API for this package (tracingapi).
// WARNING: Log functions are not implemented.
type thisSpan struct {
	opentracing opentracing.Span
}

var _ Span = &thisSpan{}

func (s *thisSpan) Context() SpanContext {
	return s.opentracing.Context()
}

func (n *thisSpan) SetBaggageItem(key, val string) Span {
	return &thisSpan{opentracing: n.opentracing.SetBaggageItem(key, val)}
}

func (n *thisSpan) BaggageItem(key string) string {
	return n.opentracing.BaggageItem(key)
}

func (n *thisSpan) SetTag(key string, value interface{}) Span {
	return &thisSpan{opentracing: n.opentracing.SetTag(key, value)}
}

func (n *thisSpan) LogFields(fields ...log.Field) {
	// Deprecated method.
}

func (n *thisSpan) LogKV(keyVals ...interface{}) {
	n.opentracing.LogKV(keyVals...)
}

func (n *thisSpan) Finish() {
	n.opentracing.Finish()
}

func (n *thisSpan) FinishWithOptions(opts FinishOptions) {
	n.opentracing.FinishWithOptions(opentracing.FinishOptions{
		FinishTime: opts.FinishTime,
		// OTHER FIELDS ARE DEPRECATED.
	})
}

func (n *thisSpan) SetOperationName(operationName string) Span {
	return &thisSpan{opentracing: n.opentracing.SetOperationName(operationName)}
}

func (n *thisSpan) Tracer() Tracer {
	return &thisTracer{opentracing: n.opentracing.Tracer()}
}

func (n *thisSpan) LogEvent(event string) {
	n.opentracing.LogEvent(event)
}

func (n *thisSpan) LogEventWithPayload(event string, payload interface{}) {
	n.opentracing.LogEventWithPayload(event, payload)
}

func (n *thisSpan) Log(data LogData) {
	n.opentracing.Log(opentracing.LogData{
		Timestamp: data.Timestamp,
		Event:     data.Event,
		Payload:   data.Payload,
	})
}

// thisTracer wraps opentracing.Tracer and implements this package Tracer api.
// WARNING: StartSpanOption is not supported in this implementation.
type thisTracer struct {
	opentracing opentracing.Tracer
}

var _ Tracer = &thisTracer{}

// StartSpan belongs to the Tracer interface.
func (n *thisTracer) StartSpan(operationName string, opts ...StartSpanOption) Span {
	// StartSpanOption is not supported for that implementation.
	return &thisSpan{opentracing: opentracing.StartSpan(operationName)}
}

// Inject belongs to the Tracer interface.
func (n *thisTracer) Inject(sp SpanContext, format interface{}, carrier interface{}) error {
	typed, ok := format.(BuiltinFormat)
	if ok {
		format = opentracing.BuiltinFormat(typed)
	}

	return n.opentracing.Inject(sp, format, carrier)
}

// Extract belongs to the Tracer interface.
func (n *thisTracer) Extract(format interface{}, carrier interface{}) (SpanContext, error) {
	typed, ok := format.(BuiltinFormat)
	if ok {
		format = opentracing.BuiltinFormat(typed)
	}

	return n.opentracing.Extract(format, carrier)
}
