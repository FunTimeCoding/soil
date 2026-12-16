package stall_client

func WithLong() Option {
	return func(b *Builder) {
		b.Long()
	}
}
