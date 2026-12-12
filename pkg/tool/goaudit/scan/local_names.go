package scan

import (
	"go/ast"
	"go/token"
)

func localNames(f *ast.FuncDecl) map[string]bool {
	result := map[string]bool{}
	fields := func(l *ast.FieldList) {
		if l == nil {
			return
		}

		for _, field := range l.List {
			for _, n := range field.Names {
				result[n.Name] = true
			}
		}
	}
	fields(f.Type.Params)
	ast.Inspect(
		f.Body,
		func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncLit:
				fields(v.Type.Params)
			case *ast.AssignStmt:
				if v.Tok == token.DEFINE {
					for _, e := range v.Lhs {
						if i, okay := e.(*ast.Ident); okay {
							result[i.Name] = true
						}
					}
				}
			}

			return true
		},
	)

	return result
}
