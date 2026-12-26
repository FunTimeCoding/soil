package stream_tester

import "net/http"

func WithMiddleware(wrap ...func(http.Handler) http.Handler) Option {
	return func(o *Tester) {
		o.wrap = wrap
	}
}
