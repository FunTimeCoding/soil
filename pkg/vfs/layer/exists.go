package layer

func (l *Layer) Exists(path string) bool {
	stat, e := l.Stat(path)

	return e == nil && !stat.IsDir()
}
