package tracer

import (
	"context"
	"fmt"

	"github.com/opentracing/opentracing-go"
)

type (
	System          = string
	ConsumingStatus = string
	FinishSpan      func(ConsumingStatus)
)

const (
	SystemDataBus System = "databus"
	SystemQueues  System = "queues"

	ConsumingStatusAck   ConsumingStatus = "ack"
	ConsumingStatusNack  ConsumingStatus = "nack"
	ConsumingStatusDefer ConsumingStatus = "defer"

	operationProduce   = "produce"   // to databus
	operationPublish   = "publish"   // to queues
	operationConsume   = "consume"   // from databus
	operationSubscribe = "subscribe" // from queues

	destinationKind = "topic"
)

func TraceSending(ctx context.Context, observer Observer, schema string, system System, clientID string, callback func(context.Context) error) error {
	if !opentracing.IsGlobalTracerRegistered() {
		return callback(ctx)
	}

	operation := operationProduce
	if system == SystemQueues {
		operation = operationPublish
	}

	destination := schema
	operationName := operation + " " + destination

	var span opentracing.Span
	if spanContext := spanContextFromContext(ctx, observer); spanContext != nil {
		span = opentracing.StartSpan(operationName, opentracing.ChildOf(spanContext))
	} else {
		span = opentracing.StartSpan(operationName)
	}

	if span == nil {
		return callback(ctx)
	}

	// see https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md
	span.SetTag("messaging.system", system)
	span.SetTag("messaging.destination", destination)
	span.SetTag("messaging.destination_kind", destinationKind)
	span.SetTag("messaging."+system+".client_id", clientID)
	span.SetTag("span.kind", "PRODUCER")

	if v := requestIDFromContext(ctx, observer); v != "" {
		span.SetTag("messaging.request_id", v)
		span.SetTag("request_id", v) // global tags for all systems
	}

	var callbackErr error
	defer func() {
		if callbackErr != nil {
			span.SetTag("exception.type", fmt.Sprintf("%T", callbackErr))
			span.SetTag("exception.message", callbackErr.Error())
		}
		span.Finish()
	}()
	ctx = opentracing.ContextWithSpan(ctx, span)

	callbackErr = callback(ctx)
	return callbackErr
}

func WithConsumingSpan(ctx context.Context, observer Observer, schema string, system string, clientID string) (newCtx context.Context, finish func(ConsumingStatus)) {
	finish = func(string) {}
	newCtx = ctx

	if !opentracing.IsGlobalTracerRegistered() {
		return newCtx, finish
	}

	operation := operationConsume
	if system == SystemQueues {
		operation = operationSubscribe
	}

	destination := schema
	operationName := operation + " " + destination

	var span opentracing.Span
	if spanContext := spanContextFromContext(ctx, observer); spanContext != nil {
		span = opentracing.StartSpan(operationName, opentracing.FollowsFrom(spanContext))
	} else {
		span = opentracing.StartSpan(operationName)
	}

	if span == nil {
		return newCtx, finish
	}

	// see https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md
	span.SetTag("messaging.system", system)
	span.SetTag("messaging.destination", destination)
	span.SetTag("messaging."+system+".client_id", clientID)
	span.SetTag("span.kind", "CONSUMER")

	if v := requestIDFromContext(ctx, observer); v != "" {
		span.SetTag("messaging.request_id", v)
		span.SetTag("request_id", v) // global tags for all systems
	}

	newCtx = opentracing.ContextWithSpan(ctx, span)

	finish = func(status ConsumingStatus) {
		span.SetTag("messaging."+system+".status", status)
		span.Finish()
	}
	return newCtx, finish
}

func spanContextFromContext(ctx context.Context, observer Observer) opentracing.SpanContext {
	if span := opentracing.SpanFromContext(ctx); span != nil {
		return span.Context()
	}

	if observer == nil {
		return nil
	}

	return observer.SpanContext(ctx)
}

func requestIDFromContext(ctx context.Context, observer Observer) string {
	if observer == nil {
		return ""
	}

	return observer.RequestID(ctx)
}
