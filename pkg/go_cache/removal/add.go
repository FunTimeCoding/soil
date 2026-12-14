package removal

func (t *Tally) Add(
	size int64,
	removed bool,
	e error,
) {
	if e != nil {
		t.Failures = append(t.Failures, e)
	}

	if removed {
		t.Count++
		t.Size += size
	}
}
