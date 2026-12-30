package restricted_call

import "go/types"

func receiverName(t types.Type) string {
	if p, okay := t.(*types.Pointer); okay {
		t = p.Elem()
	}

	if n, okay := t.(*types.Named); okay {
		return n.Obj().Name()
	}

	return ""
}
