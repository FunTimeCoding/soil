package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func assertFunction(
	p *packages.Package,
	call *ast.CallExpr,
) string {
	s, okay := call.Fun.(*ast.SelectorExpr)

	if !okay {
		return ""
	}

	f, okay := p.TypesInfo.Uses[s.Sel].(*types.Func)

	if !okay || f.Pkg() == nil || f.Pkg().Path() != constant.AssertPackagePath {
		return ""
	}

	return join.Dot([]string{f.Pkg().Name(), f.Name()})
}
