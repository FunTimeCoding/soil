package usage

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/external/package_loader"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage/reading"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
)

func storeReadings(
	v *view.View,
	directory string,
	module string,
	keys map[string]bool,
	missing unloaded,
) (map[string]*reading.Store, error) {
	result := map[string]*reading.Store{}
	loaded := map[string]bool{}
	pending := map[string]bool{}

	for k := range keys {
		pending[keyPackage(k)] = true
	}

	for len(pending) > 0 {
		paths := sortedKeys(pending)
		pending = map[string]bool{}

		for _, path := range paths {
			loaded[path] = true
		}

		all, broken, _, e := package_loader.Lenient(
			directory,
			v.Tags(directory),
			paths...)

		if e != nil {
			return nil, e
		}

		noteUnloaded(missing, broken, constant.UsageLostTables)

		for _, p := range all {
			for _, f := range p.Syntax {
				file := filepath.Base(p.Fset.Position(f.Pos()).Filename)

				if strings.HasSuffix(file, soil.TestSuffix) {
					continue
				}

				for _, d := range f.Decls {
					x, okay := d.(*ast.FuncDecl)

					if !okay || x.Body == nil || x.Recv == nil {
						continue
					}

					o, okay := p.TypesInfo.Defs[x.Name].(*types.Func)

					if !okay || named_type.Owner(o) == nil {
						continue
					}

					s := readStore(p, x, module)
					result[methodKey(named_type.Owner(o), x.Name.Name)] = s

					for c := range s.Calls {
						if path := keyPackage(c); !loaded[path] {
							pending[path] = true
						}
					}
				}
			}
		}
	}

	return result, nil
}
