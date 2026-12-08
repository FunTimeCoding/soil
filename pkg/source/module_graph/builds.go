package module_graph

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"path/filepath"
	"strings"
)

func Builds(
	root string,
	path string,
) bool {
	clean := filepath.Clean(root)

	if path == filepath.Join(clean, goModConstant.ModFile) ||
		path == filepath.Join(clean, goModConstant.SumFile) {
		return true
	}

	return strings.HasSuffix(path, soil.GoExtension) &&
		!excludedAbove(clean, path)
}
