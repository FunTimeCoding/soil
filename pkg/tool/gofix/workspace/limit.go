package workspace

func (w *Workspace) Limit(allowed func(string) bool) {
	w.allowed = allowed
}
