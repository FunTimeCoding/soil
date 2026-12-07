package workspace

func (w *Workspace) Write(
	path string,
	content []byte,
) error {
	if w.permits(path) {
		w.layer.Write(path, content)
	}

	return nil
}
