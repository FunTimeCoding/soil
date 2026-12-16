package stall_client

import "time"

func WithTimeout(d time.Duration) Option {
	return func(b *Builder) {
		b.Timeout(d)
	}
}
