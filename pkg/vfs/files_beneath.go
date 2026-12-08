package vfs

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"io/fs"
	"slices"
)

func FilesBeneath(
	system fs.FS,
	directory string,
) []string {
	if !DirectoryExists(system, directory) {
		return nil
	}

	var result []string
	errors.PanicOnError(
		fs.WalkDir(
			system,
			directory,
			func(
				name string,
				entry fs.DirEntry,
				e error,
			) error {
				if e != nil {
					return e
				}

				if !entry.IsDir() {
					result = append(result, name)
				}

				return nil
			},
		),
	)
	slices.Sort(result)

	return result
}
