package usage

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage/reading"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
	"path/filepath"
	"strings"
)

func declarations(
	p *packages.Package,
	subject *types.Named,
	module string,
) (map[string]*reading.Reading, map[string]*reading.Reading) {
	stores := fieldTypes(subject)
	methods := map[string]*reading.Reading{}
	functions := map[string]*reading.Reading{}

	for _, f := range p.Syntax {
		file := filepath.Base(p.Fset.Position(f.Pos()).Filename)

		if strings.HasSuffix(file, soil.TestSuffix) {
			continue
		}

		for _, d := range f.Decls {
			x, okay := d.(*ast.FuncDecl)

			if !okay || x.Body == nil {
				continue
			}

			if x.Recv == nil {
				functions[x.Name.Name] = readBody(
					p,
					x,
					file,
					subject,
					module,
					stores,
				)

				continue
			}

			o, okay := p.TypesInfo.Defs[x.Name].(*types.Func)

			if okay && named_type.Declares(subject, o) {
				methods[x.Name.Name] = readBody(
					p,
					x,
					file,
					subject,
					module,
					stores,
				)
			}
		}
	}

	return methods, functions
}
