package target

func (t *Target) Matching(terms []string) *Target {
	result := New(t.Job, t.Namespace)
	result.Own = t.Own
	result.Favourite = t.Favourite

	for _, m := range t.Metrics {
		if matches(terms, t.Job, t.Namespace, m.Name, m.Help) {
			result.Metrics = append(result.Metrics, m)
		}
	}

	if len(result.Metrics) == 0 {
		return nil
	}

	return result
}
