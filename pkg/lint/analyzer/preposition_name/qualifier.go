package preposition_name

import "go/types"

func qualifier(own *types.Package) types.Qualifier {
	return func(p *types.Package) string {
		if p == own {
			return ""
		}

		return p.Name()
	}
}
