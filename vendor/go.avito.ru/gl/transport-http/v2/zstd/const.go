package zstd

import (
	"bytes"
	"sync"
)

const (
	defaultLevel         = 1 // the fastest (1..20)
	defaultMinimumLength = 1400

	headerContentEncoding = "Content-Encoding"
	headerAcceptEncoding  = "Accept-Encoding"
	headerContentLength   = "Content-Length"
	headerVary            = "Vary"
	headerUpgrade         = "Upgrade"

	encodingZstd = "zstd"
)

var bytesBufferPool = sync.Pool{New: func() interface{} {
	return new(bytes.Buffer)
}}
