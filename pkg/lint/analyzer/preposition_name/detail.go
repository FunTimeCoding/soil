package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/types"
)

func detail(
	o types.Object,
	q types.Qualifier,
	tag string,
) string {
	switch v := o.(type) {
	case *types.Func:
		return types.TypeString(v.Type(), q)
	case *types.Const:
		return v.Val().ExactString()
	case *types.PkgName:
		return v.Imported().Path()
	case *types.TypeName:
		return underlyingKind(v.Type(), q)
	case *types.Var:
		if tag != "" {
			return join.Space(types.TypeString(v.Type(), q), tag)
		}

		return types.TypeString(v.Type(), q)
	}

	return ""
}
