package symbol

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/types"
)

func callTarget(
	a *addition.Parameter,
	f *types.Func,
	t types.Type,
) *addition.Target {
	result := addition.NewTarget(a, f, nil, nil, nil, t, nil)
	result.Family = true

	return result
}
