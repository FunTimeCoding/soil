package share_bound

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/suppress"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/constant"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkName(
	p *packages.Package,
	results *output.Results,
	ident *ast.Ident,
) {
	c, isConstant := p.TypesInfo.Defs[ident].(*types.Const)

	if !isConstant {
		return
	}

	bound, found := bounded(ident.Name)

	if !found {
		return
	}

	v := c.Val()

	if v.Kind() != constant.Int && v.Kind() != constant.Float {
		return
	}

	value, _ := constant.Float64Val(v)

	if value <= bound {
		return
	}

	if suppress.IsSuppressed(p.Fset, p.Syntax, ident, "share_bound") {
		return
	}

	results.AddConcern(
		concern.NewPosition(
			"share_bound",
			fmt.Sprintf(
				"%s holds %g, past the %g a share cannot exceed",
				ident.Name,
				value,
				bound,
			),
			p.Fset.Position(ident.Pos()),
		),
	)
}
