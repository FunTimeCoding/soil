package move_engine

import "go/types"

func TypeMembers(o types.Object) []types.Object {
	result := []types.Object{o}
	named, okay := o.Type().(*types.Named)

	if !okay {
		return result
	}

	for method := range named.Methods() {
		result = append(result, method)
	}

	if structure, isStruct := named.Underlying().(*types.Struct); isStruct {
		for field := range structure.Fields() {
			result = append(result, field)
		}
	}

	return result
}
