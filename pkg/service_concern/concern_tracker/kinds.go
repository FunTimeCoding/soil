package concern_tracker

func (t *Tracker) Kinds() []string {
	result := make([]string, 0, len(t.kinds))

	for _, k := range t.kinds {
		result = append(result, k.Name)
	}

	return result
}
