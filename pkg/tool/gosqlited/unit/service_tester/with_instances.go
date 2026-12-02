package service_tester

func WithInstances(names ...string) Option {
	return func(o *Tester) {
		o.names = names
	}
}
