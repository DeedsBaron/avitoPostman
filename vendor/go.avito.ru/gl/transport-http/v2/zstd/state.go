package zstd

import (
	"net/http"
	"sync"
	"sync/atomic"
)

// Strategy answers if the next request should be encoded based on inner state.
type Strategy interface {
	// Get returns whether a destination endpoint supports zstd encoding.
	Get(*http.Request) bool

	// Update updates an inner state, where current is the result of Get() method, new is true for encoded response.
	Update(r *http.Request, current, new bool)
}

// StrategyProbe - second and further requests depend on the last encoded response.
func StrategyProbe() Strategy {
	var v uint32
	return &state{
		get: func(r *http.Request) bool { return atomic.LoadUint32(&v) == 1 },
		update: func(r *http.Request, current, new bool) {
			if new && new != current {
				atomic.StoreUint32(&v, 1)
			} else if !new && new != current {
				atomic.StoreUint32(&v, 0)
			}
		},
	}
}

// StrategyProbeHost - second and further requests depend on the last encoded response for each host name.
func StrategyProbeHost() Strategy {
	var m sync.Map
	return &state{
		get: func(r *http.Request) bool {
			v, ok := m.Load(r.URL.Host)
			return ok && v.(bool)
		},
		update: func(r *http.Request, current, new bool) {
			if new != current {
				m.Store(r.URL.Host, new)
			}
		},
	}
}

// StrategyConst turns on / off encoding (responses are decoded).
func StrategyConst(value bool) func() Strategy {
	return func() Strategy {
		return &state{
			get:    func(r *http.Request) bool { return value },
			update: func(r *http.Request, current, new bool) {},
		}
	}
}

type state struct {
	get    func(r *http.Request) bool
	update func(r *http.Request, current, new bool)
}

func (s *state) Get(r *http.Request) bool { return s.get(r) }

func (s *state) Update(r *http.Request, current, new bool) { s.update(r, current, new) }
