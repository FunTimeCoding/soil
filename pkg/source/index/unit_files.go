package index

func (w *Workspace) UnitFiles() map[string]bool {
	result := make(map[string]bool)

	for _, u := range w.graph.Units {
		for _, f := range u.Files {
			result[f] = true
		}
	}

	return result
}
