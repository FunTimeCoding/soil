package cache_tester

func (o *Tester) Release() {
	o.t.Helper()
	close(o.release)
}
