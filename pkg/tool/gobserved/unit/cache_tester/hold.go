package cache_tester

func (o *Tester) Hold() <-chan struct{} {
	o.t.Helper()
	o.entered = make(chan struct{})
	o.release = make(chan struct{})

	return o.entered
}
