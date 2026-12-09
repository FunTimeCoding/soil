package failure_tester

func (f *Tester) Hold(method any) {
	f.failure.Hold(method)
}
