package metric_tester

func (o *Tester) Has(name string) bool {
	_, okay := o.instances[name]

	return okay
}
