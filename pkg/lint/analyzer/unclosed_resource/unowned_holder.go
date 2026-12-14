package unclosed_resource

import "go/types"

func unownedHolder(o *types.Var) bool {
	if o == nil || isPackageVariable(o) {
		return false
	}

	t := o.Type()

	if p, okay := t.Underlying().(*types.Pointer); okay {
		t = p.Elem()
	}

	if _, okay := t.Underlying().(*types.Struct); !okay {
		return false
	}

	return !carriesObligation(o.Type())
}
