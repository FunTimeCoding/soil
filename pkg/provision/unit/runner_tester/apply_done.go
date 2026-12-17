package runner_tester

func (o *Tester) ApplyDone() <-chan struct{} {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	return o.applyDone
}
