package sqlite_instance

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"path/filepath"
)

func (i *Instance) Validate() error {
	if filepath.IsAbs(i.Path) {
		return nil
	}

	return validation.New(
		"instance %s path is not absolute: %q",
		i.Name,
		i.Path,
	)
}
