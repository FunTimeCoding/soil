package named_type

import "go/types"

func Declares(
	n *types.Named,
	f *types.Func,
) bool {
	o := Owner(f)

	return o != nil && Same(o, n)
}
