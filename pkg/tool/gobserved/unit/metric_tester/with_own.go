package metric_tester

func WithOwn(namespaces ...string) Option {
	return func(o *Tester) {
		o.own = namespaces
	}
}
