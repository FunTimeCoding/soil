package metric_tester

func WithFavourites(jobs ...string) Option {
	return func(o *Tester) {
		o.favourites = jobs
	}
}
