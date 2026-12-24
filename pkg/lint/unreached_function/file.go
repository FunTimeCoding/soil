package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/unreached_file"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/ast"
	"go/token"
)

func file(
	set *token.FileSet,
	f *ast.File,
	relative string,
	prefix string,
	keep map[string]string,
	reached map[string]bool,
) *unreached_file.File {
	result := unreached_file.New(relative)
	functions, other := 0, false

	for _, d := range f.Decls {
		g, okay := d.(*ast.FuncDecl)

		if !okay {
			if gen, isGeneral := d.(*ast.GenDecl); isGeneral && gen.Tok != token.IMPORT {
				other = true
			}

			continue
		}

		functions++
		live, known := reached[set.Position(g.Name.Pos()).String()]

		if !known || live {
			continue
		}

		n := join.Empty(prefix, functionName(g))

		if _, kept := keep[n]; kept {
			result.Kept = append(result.Kept, n)

			continue
		}

		result.Unreached = append(result.Unreached, n)
	}

	if len(result.Unreached) == 0 && len(result.Kept) == 0 {
		return nil
	}

	result.Whole = !other && len(result.Kept) == 0 &&
		len(result.Unreached) == functions

	return result
}
