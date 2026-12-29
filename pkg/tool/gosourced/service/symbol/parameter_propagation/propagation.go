package parameter_propagation

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"go/ast"
	"go/token"
)

type Propagation struct {
	set     *token.FileSet
	scope   *package_scope.Scope
	queued  map[*ast.FuncDecl]bool
	pending []*addition.Parameter
	results *output.Results
}
