package gofix

import "github.com/funtimecoding/soil/pkg/source/resolve"

func listReported(
	directory string,
	patterns []string,
) (map[string]bool, error) {
	return resolve.ListPackages(directory, patterns...)
}
