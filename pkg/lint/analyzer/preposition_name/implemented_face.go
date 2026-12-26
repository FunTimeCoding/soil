package preposition_name

import "go/types"

func implementedFace(
	receiver types.Type,
	result types.Type,
) bool {
	named, okay := result.(*types.Named)

	if !okay {
		return false
	}

	i, okay := named.Underlying().(*types.Interface)

	if !okay || i.Empty() {
		return false
	}

	return types.Implements(receiver, i)
}
