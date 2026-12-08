package struct_literal

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func ownedType(
	p *packages.Package,
	sel *ast.SelectorExpr,
	module string,
	s *load_source.Source,
) *types.TypeName {
	o, okay := p.TypesInfo.Uses[sel.Sel]

	if !okay {
		return nil
	}

	typeName, okay := o.(*types.TypeName)

	if !okay {
		return nil
	}

	_, isStruct := typeName.Type().Underlying().(*types.Struct)

	if !isStruct {
		return nil
	}

	a := typeName.Pkg()

	if a == nil {
		return nil
	}

	path := a.Path()

	if path != module && !strings.HasPrefix(path, fmt.Sprintf("%s/", module)) {
		return nil
	}

	if s.Generated(p.Fset.PositionFor(typeName.Pos(), false).Filename) {
		return nil
	}

	return typeName
}
