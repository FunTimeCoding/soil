package reshape_tester

func (o *Tester) Value(
	v any,
	keys ...string,
) any {
	o.t.Helper()
	result, found := lookup(v, keys)

	if !found {
		o.t.Fatalf("schema has no %v", keys)
	}

	return result
}
