package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/types"
)

func carrier(t types.Type) bool {
	if p, okay := t.(*types.Pointer); okay {
		t = p.Elem()
	}

	n, okay := t.(*types.Named)

	if !okay || n.Obj().Pkg() == nil {
		return false
	}

	path := n.Obj().Pkg().Path()
	name := n.Obj().Name()

	return path == constant.ContextPackage && name == constant.ContextType ||
		path == constant.HTTPPackage && name == constant.RequestType
}
