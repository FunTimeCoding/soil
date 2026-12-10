package layer

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
)

func (l *Layer) touch(path string) {
	if _, seen := l.originals[path]; seen || l.unread[path] {
		return
	}

	before, e := l.Read(path)

	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		errors.PanicOnError(e)
	}

	l.originals[path] = before
	l.order = append(l.order, path)
}
