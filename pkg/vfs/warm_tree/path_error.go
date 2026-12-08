package warm_tree

import "io/fs"

func pathError(
	operation string,
	name string,
	e error,
) error {
	return &fs.PathError{Op: operation, Path: name, Err: e}
}
