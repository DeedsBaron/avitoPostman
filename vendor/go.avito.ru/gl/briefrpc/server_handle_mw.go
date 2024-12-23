package briefrpc

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	clientCanceledCode = 499
)

func handleWithMetricsMW(m Metrics, inner handleFunc) handleFunc {
	return func(pattern string, handler http.Handler) {
		inner.Handle(pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			wrapper := &responseWrapper{ResponseWriter: w}

			started := time.Now()
			defer func() {
				duration := time.Since(started)

				code := wrapper.StatusCode

				if errors.Is(r.Context().Err(), context.Canceled) {
					code = clientCanceledCode
				}

				key := "service.api." +
					strings.ReplaceAll(r.URL.Path, "/", "") +
					"_" +
					r.Method +
					".request_time." +
					strconv.Itoa(code)

				m.Duration(key, duration)
			}()
			handler.ServeHTTP(wrapper, r)
		}))
	}
}
