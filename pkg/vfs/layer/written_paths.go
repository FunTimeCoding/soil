package layer

func (l *Layer) writtenPaths() map[string][]byte {
	result := map[string][]byte{}

	for _, c := range l.stack() {
		for path := range c.removed {
			delete(result, path)
		}

		for path, b := range c.written {
			result[path] = b
		}

		for path := range c.renamed {
			result[path] = nil
		}
	}

	return result
}
