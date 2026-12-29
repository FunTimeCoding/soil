package concern_report

func (r *Report) Count(kind string) int {
	result := 0

	for _, c := range r.Concerns {
		if c.Kind == kind {
			result++
		}
	}

	return result
}
