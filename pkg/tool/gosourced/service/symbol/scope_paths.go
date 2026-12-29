package symbol

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"sort"
	"strings"
)

func (s *Service) scopePaths(
	v *view.View,
	directory string,
	packagePath string,
) []string {
	if !strings.HasSuffix(packagePath, goModConstant.RecursivePattern) {
		return []string{packagePath}
	}

	scope := package_scope.New(packagePath)
	var result []string

	for path := range v.Snapshot(directory).Graph().Units {
		if scope.Contains(path) {
			result = append(result, path)
		}
	}

	sort.Strings(result)

	return result
}
