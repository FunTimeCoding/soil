package stream_tester

func WithProtected(protected bool) Option {
	return func(o *Tester) {
		o.protected = protected
	}
}
