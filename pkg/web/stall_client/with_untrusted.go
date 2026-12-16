package stall_client

func WithUntrusted() Option {
	return func(b *Builder) {
		b.Untrusted()
	}
}
