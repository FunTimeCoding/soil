package parameter_propagation

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"go/ast"
	"go/token"
)

func New(
	set *token.FileSet,
	scope *package_scope.Scope,
	results *output.Results,
) *Propagation {
	return &Propagation{
		set:     set,
		scope:   scope,
		queued:  map[*ast.FuncDecl]bool{},
		results: results,
	}
}
