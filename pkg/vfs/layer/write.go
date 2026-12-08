package layer

func (l *Layer) Write(
	path string,
	content []byte,
) {
	l.touch(path)
	delete(l.removed, path)
	delete(l.renamed, path)
	l.written[path] = content
	l.writes++
}
