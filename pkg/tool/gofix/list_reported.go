package gofix

import "github.com/funtimecoding/soil/pkg/source/resolve"

func listReported(
	directory string,
	tags []string,
	patterns []string,
) (map[string]bool, error) {
	return resolve.ListPackages(directory, tags, patterns...)
}
