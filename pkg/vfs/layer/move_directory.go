package layer

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"path/filepath"
)

func (l *Layer) MoveDirectory(
	from string,
	to string,
) {
	for _, path := range l.filesBeneath(from) {
		relative, e := filepath.Rel(from, path)
		errors.PanicOnError(e)
		l.Move(path, filepath.Join(to, relative))
	}

	l.directories[from] = true
}
