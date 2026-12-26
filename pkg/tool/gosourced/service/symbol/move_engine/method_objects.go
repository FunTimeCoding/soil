package move_engine

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func MethodObjects(
	loaded []*packages.Package,
	packagePath string,
	typeName string,
	methods []string,
) []types.Object {
	p := symbol_locator.FindPackage(loaded, packagePath)

	if p == nil {
		return nil
	}

	n := NamedType(p, typeName)

	if n == nil {
		return nil
	}

	var result []types.Object

	for m := range n.Methods() {
		if slices.Contains(methods, m.Name()) {
			result = append(result, m)
		}
	}

	return result
}
