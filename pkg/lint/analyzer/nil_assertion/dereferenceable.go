package nil_assertion

import "go/types"

func dereferenceable(v types.Type) bool {
	if v == nil || isErrorValue(v) {
		return false
	}

	switch v.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Slice:
		return true
	}

	return false
}
