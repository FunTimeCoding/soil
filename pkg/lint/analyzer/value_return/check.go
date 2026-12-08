package value_return

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func Check(
	p *packages.Package,
	results *output.Results,
	s *load_source.Source,
) {
	if p.Module == nil {
		return
	}

	module := p.Module.Path

	for _, file := range p.Syntax {
		if ast.IsGenerated(file) {
			continue
		}

		ast.Inspect(
			file,
			func(n ast.Node) bool {
				f, okay := n.(*ast.FuncDecl)

				if !okay || f.Type.Results == nil {
					return true
				}

				for _, result := range f.Type.Results.List {
					tv := p.TypesInfo.TypeOf(result.Type)

					if tv == nil {
						continue
					}

					named, okay := tv.(*types.Named)

					if !okay {
						continue
					}

					_, isStruct := named.Underlying().(*types.Struct)

					if !isStruct {
						continue
					}

					a := named.Obj().Pkg()

					if a == nil {
						continue
					}

					path := a.Path()

					if path != module && !strings.HasPrefix(
						path,
						fmt.Sprintf("%s/", module),
					) {
						continue
					}

					declared := s.Syntax(
						p.Fset.PositionFor(named.Obj().Pos(), false).Filename,
					)

					if declared != nil && (ast.IsGenerated(declared) ||
						isValueType(declared, named.Obj().Name())) {
						continue
					}

					results.AddConcern(
						concern.NewPosition(
							"value_return",
							fmt.Sprintf(
								"%s returns %s.%s by value",
								f.Name.Name,
								a.Name(),
								named.Obj().Name(),
							),
							p.Fset.Position(f.Pos()),
						),
					)
				}

				return true
			},
		)
	}
}
