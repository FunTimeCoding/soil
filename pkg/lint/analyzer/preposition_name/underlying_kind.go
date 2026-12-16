package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/types"
)

func underlyingKind(
	t types.Type,
	q types.Qualifier,
) string {
	switch t.Underlying().(type) {
	case *types.Struct:
		return constant.UnderlyingStruct
	case *types.Interface:
		return constant.UnderlyingInterface
	}

	return types.TypeString(t.Underlying(), q)
}
