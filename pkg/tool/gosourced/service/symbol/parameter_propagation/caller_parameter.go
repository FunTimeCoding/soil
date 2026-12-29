package parameter_propagation

import (
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func callerParameter(
	owner *packages.Package,
	path []ast.Node,
	want types.Type,
) (string, int) {
	if !distinctType(want) {
		return "", 0
	}

	for _, n := range path {
		var signature *ast.FuncType

		switch f := n.(type) {
		case *ast.FuncLit:
			signature = f.Type
		case *ast.FuncDecl:
			signature = f.Type
		default:
			continue
		}

		name := ""
		count := 0

		for _, field := range signature.Params.List {
			if !types.Identical(owner.TypesInfo.TypeOf(field.Type), want) {
				continue
			}

			count += max(len(field.Names), 1)

			if len(field.Names) > 0 {
				name = field.Names[0].Name
			}
		}

		if count > 0 {
			return name, count
		}
	}

	return "", 0
}
