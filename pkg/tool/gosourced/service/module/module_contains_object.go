package module

import "go/types"

func moduleContainsObject(
	modulePath string,
	o types.Object,
) bool {
	return o != nil &&
		o.Pkg() != nil &&
		moduleContains(modulePath, o.Pkg().Path())
}
