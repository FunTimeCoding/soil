package caller_count

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/module_path"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func Count(
	loaded []*packages.Package,
	subject *types.Named,
) map[string]map[Key]int {
	home := subject.Obj().Pkg().Path()
	result := map[string]map[Key]int{}

	for _, p := range loaded {
		if p.Module == nil || !p.Module.Main {
			continue
		}

		for _, f := range p.Syntax {
			file := p.Fset.Position(f.Pos()).Filename
			ast.Inspect(
				f,
				func(n ast.Node) bool {
					i, okay := n.(*ast.Ident)

					if !okay {
						return true
					}

					o, okay := p.TypesInfo.Uses[i].(*types.Func)

					if !okay || !named_type.Declares(subject, o) {
						return true
					}

					path := strings.TrimSuffix(
						p.PkgPath,
						constant.TestClauseSuffix,
					)

					if result[o.Name()] == nil {
						result[o.Name()] = map[Key]int{}
					}

					result[o.Name()][Key{
						Kind:        callerKind(path, home, file),
						PackagePath: module_path.Relative(p.Module.Path, path),
						Function:    enclosing(f, i.Pos()),
					}]++

					return true
				},
			)
		}
	}

	return result
}
