package layer

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/named_entry"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func (l *Layer) Stat(path string) (fs.FileInfo, error) {
	name := filepath.Base(path)
	content, written, removed, source, at := l.lookup(path)

	if written {
		return named_entry.New(
			name,
			tree_entry.New(int64(len(content)), time.Time{}, false, false),
		), nil
	}

	if at != nil {
		stat, e := at.statBelow(source)

		if e != nil {
			return nil, e
		}

		return named_entry.New(
			name,
			tree_entry.New(stat.Size(), stat.ModTime(), false, false),
		), nil
	}

	for p := range l.writtenPaths() {
		if beneath(path, p) {
			return named_entry.New(
				name,
				tree_entry.New(0, time.Time{}, true, false),
			), nil
		}
	}

	if removed || l.movedAway(path) {
		return nil, fs.ErrNotExist
	}

	if t, relative, found := l.trees.FindTree(path); found {
		e, listed := t.Entry(relative)

		if !listed {
			return nil, fs.ErrNotExist
		}

		return named_entry.New(name, e), nil
	}

	return os.Stat(path)
}
