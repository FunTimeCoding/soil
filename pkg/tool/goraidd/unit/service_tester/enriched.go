package service_tester

func (o *Tester) Enriched() []string {
	o.t.Helper()
	var result []string

	for _, f := range o.Fights() {
		if f.Enriched {
			result = append(result, f.Filename)
		}
	}

	return result
}
