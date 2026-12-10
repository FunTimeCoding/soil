package layer

func (l *Layer) Holds(path string) bool {
	_, held := l.originals[path]

	return held
}
