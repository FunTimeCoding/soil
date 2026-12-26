package symbol_locator

import "go/types"

func StructField(
	named *types.Named,
	name string,
) *types.Var {
	structure, okay := named.Underlying().(*types.Struct)

	if !okay {
		return nil
	}

	for f := range structure.Fields() {
		if f.Name() == name {
			return f
		}
	}

	return nil
}
