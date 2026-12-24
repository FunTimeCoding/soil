package store_tester

func WithPath(path string) Option {
	return func(o *Tester) {
		o.path = path
	}
}
