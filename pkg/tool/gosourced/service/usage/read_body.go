package usage

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage/reading"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func readBody(
	p *packages.Package,
	d *ast.FuncDecl,
	file string,
	subject *types.Named,
	module string,
	stores map[string]bool,
) *reading.Reading {
	result := reading.NewReading(d.Name.Name, file)

	for _, f := range d.Type.Params.List {
		if n := named_type.Named(p.TypesInfo.TypeOf(f.Type)); n != nil && stores[named_type.Qualified(n)] {
			result.Step = true
		}
	}

	ast.Inspect(
		d.Body,
		func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				s := p.TypesInfo.Selections[x]

				if s == nil || s.Kind() != types.FieldVal {
					return true
				}

				if r := named_type.Named(s.Recv()); r != nil && named_type.Same(r, subject) {
					result.Fields[x.Sel.Name] = true
				}
			case *ast.Ident:
				readUse(p, x, subject, module, result)
			}

			return true
		},
	)

	return result
}
