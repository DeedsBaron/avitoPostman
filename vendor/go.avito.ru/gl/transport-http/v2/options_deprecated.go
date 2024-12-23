package transport

import "net/http"

// Deprecated: use WithMW
func WithWM(wm ...func(http.RoundTripper) http.RoundTripper) Option {
	return optionFunc(func(o *options) { o.mw = append(o.mw, wm...) })
}
