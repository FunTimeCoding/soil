package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
)

func recorderParameters(f *ast.File) []string {
	var result []string

	for _, d := range f.Decls {
		g, okay := d.(*ast.FuncDecl)

		if !okay || g.Recv != nil || g.Name.Name != constant.NewFunction {
			continue
		}

		for _, field := range g.Type.Params.List {
			m, okay := field.Type.(*ast.SelectorExpr)

			if !okay || m.Sel.Name != constant.RecorderType {
				continue
			}

			if i, okay := m.X.(*ast.Ident); !okay ||
				i.Name != constant.FacePackage {
				continue
			}

			for _, n := range field.Names {
				result = append(result, n.Name)
			}
		}
	}

	return result
}
