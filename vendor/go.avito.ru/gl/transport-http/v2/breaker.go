package transport

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/sony/gobreaker"
)

// ErrCircuitBreakerIsOpen is a single error that can be used by clients to detect if we are currently in opened
// circuit breaker state. It wraps gobreaker.ErrOpenState to maintain compatibility with previous versions of the library.
// Error can be checked in the following way:
//
//	if errors.Is(err, transport.ErrCircuitBreakerIsOpen) {
//		// do something
//	}
var ErrCircuitBreakerIsOpen = fmt.Errorf("previous requests finished with timeout errors: %w", gobreaker.ErrOpenState)

type breakerObserver interface {
	setCurrentOperation(method, name string)
	onStateChange(name string, from, to gobreaker.State)
}

type breaker struct {
	breaker         *gobreaker.CircuitBreaker
	breakerObserver breakerObserver

	doer doer
	// Store err.Error() inside. We do not store error itself because atomic.Value requires
	// exactly the same type to be stored every time.
	lastErrStr atomic.Value
}

func newBreaker(o *options, doer doer, observer breakerObserver) *breaker {
	volume := uint32(o.breakerRequestVolumeThreshold)
	threshold := uint64(o.breakerErrorPercentThreshold)

	readyToTrip := func(counts gobreaker.Counts) bool {
		if counts.Requests < volume {
			return false
		}
		percent := (uint64(counts.TotalFailures) * 100) / uint64(counts.Requests)
		return percent >= threshold
	}

	b := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:          o.appName,            // no matter
		MaxRequests:   1,                    // one request to probe in half-open state to close breaker
		Interval:      time.Minute,          // time window of counters // one bucket =(
		Timeout:       o.breakerSleepWindow, // open state duration
		ReadyToTrip:   readyToTrip,
		IsSuccessful:  isNotTimeout,
		OnStateChange: observer.onStateChange,
	})

	return &breaker{breaker: b, breakerObserver: observer, doer: doer}
}

func (b *breaker) Do(r *http.Request) (*http.Response, error) {
	// Note: actually this is not absolutely correct, as it is possible,
	// that between this call and execution of the request,
	// another call to Do() will be made and it will change the operation.
	//
	// But we mainly control state of the destination (as breaker is per destination),
	// so this is a trade-off to avoid additional complexity.
	b.breakerObserver.setCurrentOperation(r.Method, r.URL.Path)

	resRaw, err := b.breaker.Execute(func() (interface{}, error) {
		return b.doer.Do(r)
	})

	err = b.normalizeError(err)

	if res, ok := resRaw.(*http.Response); ok {
		return res, err
	}

	return nil, err
}

func (b *breaker) normalizeError(err error) error {
	switch {
	case errors.Is(err, gobreaker.ErrTooManyRequests), errors.Is(err, gobreaker.ErrOpenState):
		lastErrStr, _ := b.lastErrStr.Load().(string)

		return fmt.Errorf("%w: last error was %s", ErrCircuitBreakerIsOpen, lastErrStr)
	case err != nil:
		b.lastErrStr.Store(err.Error())
		return err
	default:
		b.lastErrStr.Store("unknown")
		return nil
	}
}

func isNotTimeout(err error) bool {
	return err == nil || !isTimeout(err)
}

func isTimeout(err error) bool {
	var netErr net.Error
	switch {
	case err == nil:
		return false
	case os.IsTimeout(err):
		return true
	case errors.As(err, &netErr) && netErr.Timeout():
		return true
	case errors.Is(err, context.DeadlineExceeded):
		return true
	default:
		return false
	}
}
