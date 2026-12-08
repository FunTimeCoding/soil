package layer

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"os"
	"path/filepath"
	"syscall"
)

func renameFile(
	from string,
	to string,
) error {
	system.EnsurePathExists(filepath.Dir(to))
	e := os.Rename(from, to)

	if errors.Is(e, syscall.EXDEV) {
		system.MoveCopy(from, to)

		return nil
	}

	return e
}
