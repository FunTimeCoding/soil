package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func (t *Tree) readVersion(relative string) (*tree_entry.Entry, []byte, error) {
	r, e := os.OpenRoot(t.root)

	if e != nil {
		return nil, nil, e
	}

	defer errors.LogClose(r)
	file, f := r.Open(filepath.FromSlash(relative))

	if f != nil {
		return nil, nil, f
	}

	defer errors.LogClose(file)
	i, g := file.Stat()

	if g != nil {
		return nil, nil, g
	}

	if i.IsDir() {
		return nil, nil, fs.ErrNotExist
	}

	content, h := io.ReadAll(file)

	if h != nil {
		return nil, nil, h
	}

	return tree_entry.New(i.Size(), i.ModTime(), false, false), content, nil
}
