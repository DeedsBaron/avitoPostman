package transport

import "time"

// Metrics sends metrics.
type Metrics interface {
	Count(string, interface{})
	Duration(string, time.Duration)
}
