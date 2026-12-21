package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
)

func (t *Tree) Content(p string) ([]byte, bool) {
	b, e := t.ReadFile(p)

	if errors.Is(e, fs.ErrNotExist) {
		return nil, false
	}

	errors.Panic(e)

	return b, true
}
