package scan

import (
	"github.com/funtimecoding/soil/pkg/source"
	"slices"
	"strings"
)

func underTestHome(path string) bool {
	if source.IsTestdataPath(path) {
		return false
	}

	return slices.ContainsFunc(strings.Split(path, "/"), source.IsTestHome)
}
