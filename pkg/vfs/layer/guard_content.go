package layer

func (l *Layer) GuardContent(
	path string,
	expected []byte,
) {
	if _, guarded := l.expected[path]; !guarded {
		l.expected[path] = expected
	}
}
