package service_tester

func (t *Tester) Stop() {
	t.stopOnce.Do(func() { close(t.stop) })
}
