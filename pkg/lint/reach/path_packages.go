package reach

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

func PathPackages(
	root string,
	paths []string,
) []string {
	result := map[string]bool{}

	for _, p := range paths {
		absolute := filepath.Join(root, p)

		if system.DirectoryExists(absolute) {
			if hasGoBeneath(absolute) {
				result[join.Empty(
					directoryPattern(p),
					goModConstant.RecursivePattern,
				)] = true
			}

			continue
		}

		directory := filepath.Dir(p)

		if strings.HasSuffix(p, soil.GoExtension) &&
			!inExcludedDirectory(directory) {
			result[directoryPattern(directory)] = true
		}
	}

	return slices.Sorted(maps.Keys(result))
}
