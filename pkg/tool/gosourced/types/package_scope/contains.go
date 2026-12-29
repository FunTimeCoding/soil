package package_scope

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/module_path"
	"slices"
	"strings"
)

func (s *Scope) Contains(packagePath string) bool {
	return len(s.Patterns) == 0 || slices.ContainsFunc(
		s.Patterns,
		func(pattern string) bool {
			base, subtree := strings.CutSuffix(
				pattern,
				goModConstant.RecursivePattern,
			)

			if subtree {
				return module_path.Contains(base, packagePath)
			}

			return packagePath == base
		},
	)
}
