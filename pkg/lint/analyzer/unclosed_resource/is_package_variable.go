package unclosed_resource

import "go/types"

func isPackageVariable(o *types.Var) bool {
	return o != nil && o.Pkg() != nil && o.Parent() == o.Pkg().Scope()
}
