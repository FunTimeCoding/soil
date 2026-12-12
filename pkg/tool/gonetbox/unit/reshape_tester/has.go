package reshape_tester

func (o *Tester) Has(
	v any,
	keys ...string,
) bool {
	o.t.Helper()
	_, found := lookup(v, keys)

	return found
}
