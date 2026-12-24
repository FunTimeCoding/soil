package oversize_tester

func WithLimits(
	tokenLimit int,
	embedTokenLimit int,
) Option {
	return func(o *Tester) {
		o.tokenLimit = tokenLimit
		o.embedTokenLimit = embedTokenLimit
	}
}
