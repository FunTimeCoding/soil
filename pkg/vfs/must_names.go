package vfs

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
)

func MustNames(
	system fs.FS,
	directory string,
) []string {
	entries, e := fs.ReadDir(system, directory)
	errors.PanicOnError(e)
	result := make([]string, 0, len(entries))

	for _, entry := range entries {
		result = append(result, entry.Name())
	}

	return result
}
