package layer

func (l *Layer) Rewrite(
	path string,
	expected []byte,
	content []byte,
) {
	l.GuardContent(path, expected)
	l.Write(path, content)
}
