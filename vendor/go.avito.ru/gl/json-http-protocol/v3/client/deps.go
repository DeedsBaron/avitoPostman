package client

import (
	"net/http"
	"time"
)

type Metrics interface {
	Duration(string, time.Duration)
	Count(string, interface{})
}

type TransportCreator interface {
	CreateTransport(name string, nfr interface{}) http.RoundTripper
}

type JsonDecoder interface {
	DecodeDTO(b []byte, obj interface{}) error
}
