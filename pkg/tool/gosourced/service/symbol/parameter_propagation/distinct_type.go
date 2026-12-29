package parameter_propagation

import "go/types"

func distinctType(t types.Type) bool {
	if p, okay := t.(*types.Pointer); okay {
		t = p.Elem()
	}

	n, okay := types.Unalias(t).(*types.Named)

	if !okay {
		return false
	}

	_, basic := n.Underlying().(*types.Basic)

	return !basic
}
