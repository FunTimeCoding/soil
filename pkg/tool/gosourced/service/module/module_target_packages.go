package module

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/module_symbol"
	"go/types"
)

func moduleTargetPackages(
	v *view.View,
	directory string,
	symbols []*module_symbol.Symbol,
	modulePath string,
	newModulePath string,
) map[string]*types.Package {
	result := make(map[string]*types.Package)

	for _, symbol := range symbols {
		target := moduleTargetPath(
			symbol.PackagePath,
			modulePath,
			newModulePath,
		)

		if _, okay := result[target]; okay {
			continue
		}

		result[target] = loadModulePackage(v, directory, target)
	}

	return result
}
