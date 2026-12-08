package nil_assertion

import "go/types"

func isErrorValue(v types.Type) bool {
	return implementsError(v) && types.IsInterface(v)
}
