package cache_tester

func (o *Tester) GetFailure(
	key string,
	e error,
) error {
	o.t.Helper()
	o.failure = e
	defer func() { o.failure = nil }()
	_, result := o.cache.Get(key, o.build)

	return result
}
