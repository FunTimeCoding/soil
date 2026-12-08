package layer

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
)

func (l *Layer) touch(path string) {
	if _, seen := l.original[path]; seen || l.unread[path] {
		return
	}

	before, e := l.Read(path)

	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		errors.PanicOnError(e)
	}

	l.original[path] = before
	l.order = append(l.order, path)
}
