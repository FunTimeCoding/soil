package parameter_propagation

import (
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func visibleType(
	owner *packages.Package,
	position token.Pos,
	name string,
) types.Type {
	scope := owner.Types.Scope().Innermost(position)

	if scope == nil {
		return nil
	}

	_, o := scope.LookupParent(name, position)

	if o == nil {
		return nil
	}

	return o.Type()
}
