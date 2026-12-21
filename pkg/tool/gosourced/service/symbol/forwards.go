package symbol

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/types"
)

func forwards(
	enclosing *addition.Target,
	expression string,
	parameter types.Type,
) bool {
	return enclosing != nil &&
		enclosing.Addition.Parameter == expression &&
		types.AssignableTo(enclosing.Type, parameter)
}
