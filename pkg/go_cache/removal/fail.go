package removal

func (t *Tally) Fail(e error) {
	t.Failures = append(t.Failures, e)
}
