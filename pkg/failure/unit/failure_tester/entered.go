package failure_tester

func (f *Tester) Entered(method any) <-chan struct{} {
	return f.failure.Entered(method)
}
