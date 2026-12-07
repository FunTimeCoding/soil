package gofix

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"path/filepath"
)

func rootRelative(
	root string,
	path string,
) string {
	result, e := filepath.Rel(root, path)
	errors.PanicOnError(e)

	return filepath.ToSlash(result)
}
