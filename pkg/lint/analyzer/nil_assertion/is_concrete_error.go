package nil_assertion

import "go/types"

func isConcreteError(v types.Type) bool {
	return implementsError(v) && !types.IsInterface(v)
}
