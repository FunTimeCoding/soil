package usage

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/module_path"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage/reading"
	"go/ast"
	"golang.org/x/tools/go/packages"
	"slices"
)

func readStore(
	p *packages.Package,
	d *ast.FuncDecl,
	module string,
) *reading.Store {
	result := reading.NewStore()
	ast.Inspect(
		d.Body,
		func(n ast.Node) bool {
			c, okay := n.(*ast.CallExpr)

			if !okay {
				return true
			}

			f := called(p, c)

			if f == nil || named_type.Owner(f) == nil {
				return true
			}

			o := named_type.Owner(f)

			if o.Obj().Pkg().Path() == constant.GormPath &&
				o.Obj().Name() == constant.GormType {
				result.Read = result.Read ||
					slices.Contains(constant.GormReadVerbs, f.Name())
				result.Written = result.Written ||
					slices.Contains(constant.GormWriteVerbs, f.Name())

				if slices.Contains(constant.GormDestinationVerbs, f.Name()) {
					return true
				}

				for _, a := range c.Args {
					if m := model(p.TypesInfo.TypeOf(a), module); m != nil {
						result.Models[named_type.Qualified(m)] = m
					}
				}

				return true
			}

			if module_path.Contains(module, o.Obj().Pkg().Path()) {
				result.Calls[methodKey(o, f.Name())] = true
			}

			return true
		},
	)

	return result
}
