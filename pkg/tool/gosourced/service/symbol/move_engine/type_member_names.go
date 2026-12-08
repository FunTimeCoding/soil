package move_engine

import "go/types"

func TypeMemberNames(typeObject types.Object) map[string]bool {
	result := make(map[string]bool)
	named, okay := typeObject.Type().(*types.Named)

	if !okay {
		return result
	}

	for method := range named.Methods() {
		result[method.Name()] = true
	}

	structure, okay := named.Underlying().(*types.Struct)

	if !okay {
		return result
	}

	for field := range structure.Fields() {
		result[field.Name()] = true
	}

	return result
}
