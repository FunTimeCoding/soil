package store_tester

func WithTaggedFixture() Option {
	return func(o *Tester) {
		o.taggedFixture = true
	}
}
