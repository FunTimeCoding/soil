package layer

import "os"

func (l *Layer) readBelow(path string) ([]byte, error) {
	if l.parent != nil {
		return l.parent.Read(path)
	}

	if t, relative, found := l.trees.FindTree(path); found {
		return t.ReadFile(relative)
	}

	return os.ReadFile(path)
}
