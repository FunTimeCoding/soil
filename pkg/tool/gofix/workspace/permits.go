package workspace

func (w *Workspace) permits(path string) bool {
	return w.allowed == nil || w.allowed(path)
}
