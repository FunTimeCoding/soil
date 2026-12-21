package symbol

import (
	"fmt"
	"go/token"
	"go/types"
)

func probeType(
	source string,
	isType bool,
	qualifiers map[string]string,
	index map[string]*types.Package,
) (types.Type, error) {
	probe := types.NewPackage("probe", "probe")

	for name, path := range qualifiers {
		p, okay := index[path]

		if !okay {
			return nil, fmt.Errorf(
				"package %s is not in the loaded build graph",
				path,
			)
		}

		probe.Scope().Insert(types.NewPkgName(token.NoPos, probe, name, p))
	}

	t, e := types.Eval(token.NewFileSet(), probe, token.NoPos, source)

	if e != nil {
		return nil, fmt.Errorf("%s: %w", source, e)
	}

	if isType && !t.IsType() {
		return nil, fmt.Errorf("%s is not a type", source)
	}

	if !isType && !t.IsValue() {
		return nil, fmt.Errorf("%s is not a value", source)
	}

	return t.Type, nil
}
