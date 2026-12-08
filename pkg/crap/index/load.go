package index

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/crap/complexity"
	"github.com/funtimecoding/soil/pkg/crap/function"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"go/ast"
	"os"
	"strings"
)

func Load(
	root string,
	patterns ...string,
) (*Index, error) {
	o := option.New(root, build_tag.Discover(os.DirFS(root)))
	o.Strict = true
	loaded, set, e := resolve.Load(o, patterns...)

	if e != nil {
		return nil, e
	}

	result := New(root)
	seen := map[string]bool{}

	for _, p := range loaded {
		for _, file := range p.Syntax {
			path := set.File(file.Pos()).Name()

			if seen[path] ||
				strings.HasSuffix(path, soil.TestSuffix) ||
				ast.IsGenerated(file) {
				continue
			}

			seen[path] = true

			for _, d := range file.Decls {
				declaration, okay := d.(*ast.FuncDecl)

				if !okay || declaration.Body == nil {
					continue
				}

				f := function.New(
					p.PkgPath,
					path,
					set.Position(declaration.Pos()).Line,
					declaration.Name.Name,
					complexity.Complexity(declaration),
				)
				f.EndLine = set.Position(declaration.End()).Line
				f.Receiver = receiver(declaration)
				result.Add(f)
			}
		}
	}

	return result, nil
}
