package named_type

import "go/types"

func Declared(o types.Object) *types.Named {
	t, okay := o.(*types.TypeName)

	if !okay {
		return nil
	}

	n, okay := types.Unalias(t.Type()).(*types.Named)

	if !okay || n.Obj().Pkg() == nil {
		return nil
	}

	return n
}
