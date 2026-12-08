package layer

import "maps"

func (l *Layer) writtenPaths() map[string][]byte {
	result := map[string][]byte{}

	for _, c := range l.stack() {
		for path := range c.removed {
			delete(result, path)
		}

		maps.Copy(result, c.written)

		for path := range c.renamed {
			result[path] = nil
		}
	}

	return result
}
