package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/types"
)

func implementsError(v types.Type) bool {
	if v == nil {
		return false
	}

	e := types.Universe.Lookup(constant.ErrorType).Type()

	return types.Implements(v, e.Underlying().(*types.Interface))
}
