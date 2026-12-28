package named_type

import "go/types"

func Same(
	a *types.Named,
	b *types.Named,
) bool {
	return Qualified(a) == Qualified(b)
}
