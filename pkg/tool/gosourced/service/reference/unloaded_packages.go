package reference

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"
	"golang.org/x/tools/go/packages"
	"strings"
)

func unloadedPackages(broken []*packages.Package) []*references.Unloaded {
	seen := map[string]bool{}
	var result []*references.Unloaded

	for _, p := range broken {
		path := strings.TrimSuffix(p.PkgPath, constant.TestClauseSuffix)

		if seen[path] || len(p.Errors) == 0 {
			continue
		}

		seen[path] = true
		result = append(
			result,
			references.NewUnloaded(path, p.Errors[0].Error()),
		)
	}

	return result
}
