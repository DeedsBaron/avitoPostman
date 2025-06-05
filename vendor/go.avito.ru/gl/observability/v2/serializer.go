package observability

import (
	"context"
	"encoding/json"

	"go.avito.ru/gl/tracingapi"
)

// serializedContext структура с информацией для трейсинга запросов
// однобуквенные названия полей нужны для экономии места в БД
type serializedContext struct {
	SourceID    string `json:"s,omitempty"`
	Abc         string `json:"a,omitempty"`
	Endpoint    string `json:"e,omitempty"`
	Route       string `json:"r,omitempty"`
	RequestID   string `json:"i,omitempty"`
	SpanContext string `json:"c,omitempty"`
	DebugID     string `json:"d,omitempty"`
	TraceID     string `json:"t,omitempty"`
	Region      string `json:"g,omitempty"`
	Locale      string `json:"l,omitempty"`
}

// Serialize сериализует значения необходимые для трейсинга из контекста
func (o *Observer) Serialize(ctx context.Context) []byte {
	sc := serializedContext{
		SourceID:  o.SourceID(ctx),
		Abc:       o.Abc(ctx),
		Endpoint:  o.Endpoint(ctx),
		Route:     o.Route(ctx),
		RequestID: o.RequestID(ctx),
		DebugID:   o.JaegerDebugID(ctx),
		TraceID:   o.UberTraceID(ctx),
		Region:    o.Region(ctx),
		Locale:    o.Locale(ctx),
	}

	if tracingapi.IsGlobalTracerRegistered() {
		sc.SpanContext = spanContextToString(o.SpanContext(ctx))
	}

	if bytes, err := json.Marshal(sc); err != nil {
		o.logError(ctx, "failed to marshal observer's context", err)
		return nil
	} else {
		return bytes
	}
}

// WithSerialized десериализует значения необходимые для трейсинга в контекст
func (o *Observer) WithSerialized(ctx context.Context, serialized []byte) context.Context {
	if serialized == nil {
		return ctx
	}

	deserialized := serializedContext{}
	if err := json.Unmarshal(serialized, &deserialized); err != nil {
		o.logError(ctx, "failed to unmarshal observer's context from string", err)
		return ctx
	}

	ctx = o.WithSourceID(ctx, deserialized.SourceID)
	ctx = o.WithAbc(ctx, deserialized.Abc)
	ctx = o.WithEndpoint(ctx, deserialized.Endpoint)
	ctx = o.WithRoute(ctx, deserialized.Route)
	ctx = o.WithRequestID(ctx, deserialized.RequestID)
	ctx = o.withUberTraceID(ctx, deserialized.TraceID)
	ctx = o.withJaegerDebugID(ctx, deserialized.DebugID)
	ctx = o.WithRegion(ctx, deserialized.Region)
	ctx = o.WithLocale(ctx, deserialized.Locale)

	if tracingapi.IsGlobalTracerRegistered() {
		sc, err := stringToSpanContext(deserialized.SpanContext)
		if err != nil {
			o.logError(ctx, "failed to unmarshal span context", err)
			return ctx
		}

		ctx = o.WithSpanContext(ctx, sc)
	}

	return ctx
}

func (o *Observer) logError(ctx context.Context, msg string, err error) {
	if o.log != nil {
		o.log.Error(o.log.WithError(ctx, err), msg)
	}
}

func spanContextToString(sc tracingapi.SpanContext) string {
	if sc == nil {
		return ""
	}

	carrier := tracingapi.TextMapCarrier{}

	err := tracingapi.GlobalTracer().Inject(sc, tracingapi.TextMap, &carrier)
	if err != nil {
		return ""
	}

	data, err := json.Marshal(carrier)
	if err != nil {
		return ""
	}

	return string(data)
}

func stringToSpanContext(trace string) (tracingapi.SpanContext, error) {
	if trace == "" {
		return nil, nil
	}

	carrier := tracingapi.TextMapCarrier{}

	err := json.Unmarshal([]byte(trace), &carrier)
	if err != nil {
		return nil, err
	}

	c, err := tracingapi.GlobalTracer().Extract(tracingapi.TextMap, carrier)
	if err != nil {
		return nil, err
	}

	return c, nil
}
