package packages

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"go/ast"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func decorateModified(
	decorations *syntax_decoration.Set,
	set *token.FileSet,
	all []*packages.Package,
	modified map[string]*ast.File,
) error {
	for _, file := range modified {
		owner, syntax := symbol_locator.FindOwningFile(all, file.Pos())

		if syntax == nil {
			continue
		}

		if _, e := decorations.DecorateFile(set, owner, syntax); e != nil {
			return e
		}
	}

	return nil
}
