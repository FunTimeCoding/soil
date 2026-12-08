package layer

import "io/fs"

func (l *Layer) Read(path string) ([]byte, error) {
	content, written, removed, source, at := l.lookup(path)

	if removed {
		return nil, fs.ErrNotExist
	}

	if written {
		return content, nil
	}

	if at != nil {
		return at.readBelow(source)
	}

	for c := l; c != nil; c = c.parent {
		if c.parent == nil {
			return c.readBelow(path)
		}
	}

	return nil, fs.ErrNotExist
}
