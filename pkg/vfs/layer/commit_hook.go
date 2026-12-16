package layer

func (l *Layer) CommitHook(f func()) {
	l.commitHook = f
}
