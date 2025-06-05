package protocol

import "time"

const (
	DefaultWebsocketWriteTimeout = 1 * time.Second
	DefaultWebsocketReadTimeout  = 30 * time.Second
)
