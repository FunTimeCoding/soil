package stream_tester

func WithSecure(secure bool) Option {
	return func(o *Tester) {
		o.secure = secure
	}
}
