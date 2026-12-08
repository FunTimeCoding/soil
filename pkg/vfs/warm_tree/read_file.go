package warm_tree

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
	"path"
)

func (t *Tree) ReadFile(p string) ([]byte, error) {
	if !fs.ValidPath(p) {
		return nil, pathError(constant.OperationRead, p, fs.ErrInvalid)
	}

	clean := path.Clean(p)
	t.lock.Lock()
	e, found := t.entries[clean]
	cached, read := t.content[clean]
	t.lock.Unlock()

	if !found {
		return nil, pathError(constant.OperationRead, p, fs.ErrNotExist)
	}

	if e.Directory {
		return nil, pathError(constant.OperationRead, p, fs.ErrInvalid)
	}

	if read {
		return bytes.Clone(cached), nil
	}

	observed, b, f := t.readVersion(clean)

	if f != nil && !errors.Is(f, fs.ErrNotExist) {
		return nil, f
	}

	if t.install(clean, e, observed, b) && t.observe != nil {
		t.observe(clean)
	}

	if observed == nil {
		return nil, pathError(constant.OperationRead, p, fs.ErrNotExist)
	}

	return bytes.Clone(b), nil
}
