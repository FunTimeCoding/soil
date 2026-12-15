package service_tester

func (o *Tester) awaitApply() {
	o.t.Helper()
	o.AwaitRuns(1)
}
