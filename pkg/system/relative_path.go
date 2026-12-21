package system

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"path/filepath"
)

func RelativePath(
	base string,
	target string,
) string {
	result, e := filepath.Rel(base, target)
	errors.Panic(e)

	return result
}
