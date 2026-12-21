package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func failureReturn(
	p *packages.Package,
	results *types.Tuple,
	r *ast.ReturnStmt,
) bool {
	last := results.Len() - 1

	if last < 0 || len(r.Results) != results.Len() {
		return false
	}

	if !types.Identical(
		results.At(last).Type(),
		types.Universe.Lookup(constant.ErrorType).Type(),
	) {
		return false
	}

	return !p.TypesInfo.Types[r.Results[last]].IsNil()
}
