package scan

import (
	"github.com/funtimecoding/soil/pkg/source"
	"slices"
	"strings"
)

func inTestHome(path string) bool {
	if source.IsTestdataPath(path) {
		return false
	}

	return slices.ContainsFunc(strings.Split(path, "/"), source.IsTestHome)
}
