package unreached_function

import (
	"cmp"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/unreached_file"
	"go/ast"
	"golang.org/x/tools/go/packages"
	"path/filepath"
	"slices"
	"strings"
)

func files(
	loaded []*packages.Package,
	root string,
	module string,
	paths []string,
	keep map[string]string,
	reached map[string]bool,
) []*unreached_file.File {
	var result []*unreached_file.File
	seen := map[string]bool{}

	for _, p := range loaded {
		for _, f := range p.Syntax {
			name := p.Fset.Position(f.Package).Filename
			relative, e := filepath.Rel(root, name)

			if e != nil || seen[name] ||
				strings.HasPrefix(relative, soil.ParentDirectory) ||
				strings.HasSuffix(name, soil.TestSuffix) || ast.IsGenerated(f) ||
				len(paths) > 0 && !lint.Covers(paths, relative) {
				continue
			}

			seen[name] = true
			v := file(
				p.Fset,
				f,
				relative,
				qualifier(p.PkgPath, module),
				keep,
				reached,
			)

			if v != nil {
				result = append(result, v)
			}
		}
	}

	slices.SortFunc(
		result,
		func(a, b *unreached_file.File) int { return cmp.Compare(a.Path, b.Path) },
	)

	return result
}
