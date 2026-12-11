package unclosed_resource

import "go/types"

func heldType(t types.Type) (string, bool) {
	named, okay := dereference(t).(*types.Named)

	if !okay {
		return "", false
	}

	return typeKey(named.Origin().Obj()), true
}
