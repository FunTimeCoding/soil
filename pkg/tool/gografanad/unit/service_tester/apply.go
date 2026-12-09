package service_tester

func (o *Tester) Apply() []error {
	return o.Service().Apply(o.t.Context())
}
