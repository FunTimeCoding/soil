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
	if inner, okay := errors.AsType[*fs.PathError](e); okay {
		e = inner.Err
	}

	return &fs.PathError{Op: operation, Path: name, Err: e}
}
