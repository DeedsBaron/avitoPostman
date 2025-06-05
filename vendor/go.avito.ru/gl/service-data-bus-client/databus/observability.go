package databus

import (
	"context"
	"encoding/json"

	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/consume"
	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/produce"

	"github.com/opentracing/opentracing-go"
)

func WithContext(ctx context.Context, message *consume.Message, observer Observer) context.Context {
	if observer == nil {
		return ctx
	}

	ctx = observer.WithRequestID(ctx, message.Context.RequestID)
	ctx = observer.WithRoute(ctx, message.Context.Route)
	if o, ok := observer.(observerWithAbc); ok && message.Context.Abc != "" {
		ctx = o.WithAbc(ctx, message.Context.Abc)
	}
	if o, ok := observer.(observerWithLocale); ok && message.Context.Locale != "" {
		ctx = o.WithLocale(ctx, message.Context.Locale)
	}
	if o, ok := observer.(observerWithRegion); ok && message.Context.Region != "" {
		ctx = o.WithRegion(ctx, message.Context.Region)
	}

	if sc := stringToSpanContext(message.Context.Trace); sc != nil {
		ctx = observer.WithSpanContext(ctx, sc)
	}

	return ctx
}

func FromContext(ctx context.Context, observer Observer) produce.Context {
	if observer == nil {
		return produce.Context{}
	}

	trace, _ := spanContextToString(spanContext(ctx, observer))

	produceCtx := produce.Context{
		RequestID: observer.RequestID(ctx),
		Route:     observer.Route(ctx),
		Trace:     trace,
	}

	if o, ok := observer.(observerWithAbc); ok {
		produceCtx.Abc = o.Abc(ctx)
	}

	if o, ok := observer.(observerWithLocale); ok {
		produceCtx.Locale = o.Locale(ctx)
	}

	if o, ok := observer.(observerWithRegion); ok {
		produceCtx.Region = o.Region(ctx)
	}

	return produceCtx
}

func spanContext(ctx context.Context, observer Observer) opentracing.SpanContext {
	if !opentracing.IsGlobalTracerRegistered() {
		return observer.SpanContext(ctx)
	}

	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return observer.SpanContext(ctx)
	}

	return span.Context()
}

func spanContextToString(sc opentracing.SpanContext) (string, error) {
	if sc == nil {
		return "", nil
	}

	carrier := opentracing.TextMapCarrier{}
	err := opentracing.GlobalTracer().Inject(sc, opentracing.TextMap, &carrier)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(carrier)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func stringToSpanContext(trace string) opentracing.SpanContext {
	carrier := opentracing.TextMapCarrier{}
	err := json.Unmarshal([]byte(trace), &carrier)
	if err != nil {
		return nil
	}

	c, err := opentracing.GlobalTracer().Extract(opentracing.TextMap, carrier)
	if err != nil {
		return nil
	}
	return c
}
