package failure_tester

func (f *Tester) Release(method any) {
	f.failure.Release(method)
}
