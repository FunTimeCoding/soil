package service_tester

func (o *Tester) Count(
	name string,
	table string,
) int {
	o.t.Helper()

	return o.CountFile(o.Path(name), table)
}
