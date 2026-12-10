package target

func (t *Target) Used() int {
	var result int

	for _, m := range t.Metrics {
		if len(m.Users) > 0 {
			result++
		}
	}

	return result
}
