package store_tester

func WithSearchFixture() Option {
	return func(o *Tester) {
		o.searchFixture = true
	}
}
