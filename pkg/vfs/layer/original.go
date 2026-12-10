package layer

func (l *Layer) original(path string) []byte {
	for _, c := range l.stack() {
		if original, held := c.originalHere(path); held {
			return original
		}
	}

	return nil
}
