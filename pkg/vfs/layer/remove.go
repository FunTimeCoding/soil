package layer

func (l *Layer) Remove(path string) {
	l.touch(path)
	delete(l.written, path)
	delete(l.renamed, path)
	l.removed[path] = true
	l.writes++
}
