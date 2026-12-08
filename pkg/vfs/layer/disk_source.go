package layer

func (l *Layer) diskSource(path string) (string, bool) {
	for c := l; c != nil; c = c.parent {
		if c.removed[path] {
			return "", false
		}

		if _, found := c.written[path]; found {
			return "", false
		}

		if source, found := c.renamed[path]; found {
			return source, true
		}
	}

	stat, e := l.Stat(path)

	if e != nil || stat.IsDir() {
		return "", false
	}

	return path, true
}
