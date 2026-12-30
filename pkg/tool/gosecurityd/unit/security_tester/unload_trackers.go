package security_tester

func (o *Tester) UnloadTrackers() {
	o.t.Helper()
	o.debian = nil
}
