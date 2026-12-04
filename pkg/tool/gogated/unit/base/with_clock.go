package base

import "time"

func WithClock(clock func() time.Time) Option {
	return func(o *Server) {
		o.clock = clock
	}
}
