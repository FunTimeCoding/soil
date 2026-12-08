package layer

func (l *Layer) contentGuarded(path string) bool {
	for c := l; c != nil; c = c.parent {
		if _, guarded := c.expected[path]; guarded {
			return true
		}
	}

	return false
}
