package service_tester

func WithMergeLabel(label string) Option {
	return func(o *Tester) {
		o.MergeLabel = label
	}
}
