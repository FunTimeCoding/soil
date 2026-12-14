package project

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func MissingFiles(
	directory string,
	paths []string,
) []string {
	var result []string

	for _, p := range paths {
		if !system.FileExists(filepath.Join(directory, p)) {
			result = append(result, p)
		}
	}

	return result
}
