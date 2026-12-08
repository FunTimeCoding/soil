package layer

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/named_entry"
	"io/fs"
	"os"
	"path/filepath"
)

func (l *Layer) statBelow(path string) (fs.FileInfo, error) {
	if l.parent != nil {
		return l.parent.Stat(path)
	}

	if t, relative, found := l.trees.FindTree(path); found {
		e, listed := t.Entry(relative)

		if !listed {
			return nil, fs.ErrNotExist
		}

		return named_entry.New(filepath.Base(path), e), nil
	}

	return os.Stat(path)
}
