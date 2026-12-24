package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/ast"
)

func functionName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}

	return join.Empty(
		receiverName(d.Recv.List[0].Type),
		constant.NameSeparator,
		d.Name.Name,
	)
}
