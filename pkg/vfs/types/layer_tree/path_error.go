package layer_tree

import (
	"errors"
	"io/fs"
)

func pathError(
	operation string,
	name string,
	e error,
) error {
	var inner *fs.PathError

	if errors.As(e, &inner) {
		e = inner.Err
	}

	return &fs.PathError{Op: operation, Path: name, Err: e}
}
