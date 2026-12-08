package face

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"go/types"
)

func methodSignatures(named *types.Named) map[string]string {
	set := types.NewMethodSet(types.NewPointer(named))
	result := make(map[string]string, set.Len())

	for method := range set.Methods() {
		if f, okay := method.Obj().(*types.Func); okay {
			result[f.Name()] = index.Signature(f)
		}
	}

	return result
}
