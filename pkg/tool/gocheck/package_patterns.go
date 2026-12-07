package gocheck

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/reach"
)

func packagePatterns(
	root string,
	paths []string,
) []string {
	if len(paths) == 0 {
		return []string{goModConstant.AllPackages}
	}

	return reach.PathPackages(root, paths)
}
