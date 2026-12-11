package cache_tester

func (o *Tester) Builds() int {
	return int(o.builds.Load())
}
