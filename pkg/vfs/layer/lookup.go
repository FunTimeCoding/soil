package layer

func (l *Layer) lookup(path string) ([]byte, bool, bool, string, *Layer) {
	for c := l; c != nil; c = c.parent {
		if c.removed[path] {
			return nil, false, true, "", nil
		}

		if b, found := c.written[path]; found {
			return b, true, false, "", nil
		}

		if source, found := c.renamed[path]; found {
			return nil, false, false, source, c
		}
	}

	return nil, false, false, "", nil
}
