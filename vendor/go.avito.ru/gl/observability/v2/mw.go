package observability

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"go.avito.ru/gl/observability/v2/locale"
	"go.avito.ru/gl/tracingapi"
)

type serverMW struct {
	http.Handler
	observer *Observer
}

type clientMW struct {
	http.RoundTripper
	observer *Observer
}

func ServerMW(h http.Handler) http.Handler {
	return serverMW{Handler: h, observer: New()}
}

func ClientMW(rt http.RoundTripper) http.RoundTripper {
	return clientMW{RoundTripper: rt, observer: New()}
}

func (mw serverMW) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// source id (not for clients requests)
	if source := r.Header.Get(headerSourceID); source != "" {
		ctx = mw.observer.WithSourceID(ctx, source)
	}

	// request id
	if id := r.Header.Get(headerRequestID); id != "" {
		ctx = mw.observer.WithRequestID(ctx, id)
	} else {
		ctx = mw.observer.WithRequestID(ctx, requestID())
	}

	if xRoute := r.Header.Get(headerRouteID); xRoute != "" {
		ctx = mw.observer.WithRoute(ctx, xRoute)
	}

	// tracing
	if tracingapi.IsGlobalTracerRegistered() {
		sc, _ := tracingapi.GlobalTracer().Extract(
			tracingapi.HTTPHeaders,
			tracingapi.HTTPHeadersCarrier(r.Header),
		)

		if sc != nil {
			ctx = mw.observer.WithSpanContext(ctx, sc)
		}
	} else {
		ctx = mw.observer.WithObservabilityHeaders(ctx, r.Header)
	}

	if abc := r.Header.Get(headerAbc); abc != "" {
		ctx = mw.observer.WithAbc(ctx, abc)
	}

	if xLocale := r.Header.Get(headerLocale); xLocale != "" {
		_, err := locale.Parse(xLocale)
		if err != nil {
			xLocale = ""
		}

		ctx = mw.observer.WithLocale(ctx, xLocale)
	}

	if xRegion := r.Header.Get(headerRegion); xRegion != "" {
		ctx = mw.observer.WithRegion(ctx, xRegion)
	}

	if deadline := r.Header.Get(headerDeadline); deadline != "" {
		dl, _ := strconv.ParseInt(deadline, 10, 64)
		ctx = mw.observer.WithDeadline(ctx, time.UnixMilli(dl))
	}

	mw.Handler.ServeHTTP(w, r.WithContext(ctx))
}

func (mw clientMW) RoundTrip(r *http.Request) (*http.Response, error) {
	ctx := r.Context()

	// request id
	if id := r.Header.Get(headerRequestID); id == "" {
		id = mw.observer.RequestID(ctx)
		if id == "" {
			id = requestID()
		}
		r.Header[headerRequestID] = []string{id}
	}

	// X-Route
	if xRoute := r.Header.Get(headerRouteID); xRoute == "" {
		xRoute = mw.observer.Route(ctx)
		if xRoute != "" {
			r.Header[headerRouteID] = []string{xRoute}
		}
	}

	// cross-cutting context
	if tracingapi.IsGlobalTracerRegistered() {
		var sc tracingapi.SpanContext
		s := tracingapi.SpanFromContext(ctx)
		if s != nil {
			sc = s.Context()
		} else {
			sc = mw.observer.SpanContext(ctx)
		}

		if sc != nil {
			_ = tracingapi.GlobalTracer().Inject(
				sc,
				tracingapi.HTTPHeaders,
				tracingapi.HTTPHeadersCarrier(r.Header),
			)
		}
	} else {
		mw.observer.InjectObservabilityHeaders(ctx, r.Header)
	}

	if abc := mw.observer.Abc(ctx); abc != "" {
		r.Header[headerAbc] = []string{abc}
	}

	if loc := mw.observer.Locale(ctx); loc != "" && locale.Validate(loc) == nil {
		r.Header[headerLocale] = []string{loc}
	}

	if region := mw.observer.Region(ctx); region != "" {
		r.Header[headerRegion] = []string{region}
	}

	if affinity := getXAffinity(r.Context()); affinity != "" {
		r.Header[headerAffinity] = []string{affinity}
	}

	if deadline := mw.observer.Deadline(r.Context()); deadline != nil {
		r.Header[headerDeadline] = []string{strconv.FormatInt(deadline.UnixMilli(), 10)}
	}

	return mw.RoundTripper.RoundTrip(r)
}

// requestID makes UUID 4 string (36 letters)
func requestID() string {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return ""
	}

	id[6] = (id[6] & 0x0f) | 0x40 // Version 4
	id[8] = (id[8] & 0x3f) | 0x80 // Variant is 10

	dst := [36]byte{8: '-', 13: '-', 18: '-', 23: '-'}

	hex.Encode(dst[:], id[:4])
	hex.Encode(dst[9:13], id[4:6])
	hex.Encode(dst[14:18], id[6:8])
	hex.Encode(dst[19:23], id[8:10])
	hex.Encode(dst[24:], id[10:])

	return string(dst[:])
}
