package layer

func (l *Layer) originalHere(path string) ([]byte, bool) {
	if original, held := l.originals[path]; held {
		return original, true
	}

	if !l.unread[path] {
		return nil, false
	}

	original, e := l.readBelow(path)

	if e != nil {
		return nil, true
	}

	return original, true
}
