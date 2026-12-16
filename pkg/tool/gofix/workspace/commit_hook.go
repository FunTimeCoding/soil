package workspace

func (w *Workspace) CommitHook(f func()) {
	w.layer.CommitHook(f)
}
