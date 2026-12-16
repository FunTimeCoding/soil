package restricted_literal

import "go/types"

func findNamed(
	p *types.Package,
	path string,
	symbol string,
	seen map[*types.Package]bool,
) *types.Named {
	if p == nil || seen[p] {
		return nil
	}

	seen[p] = true

	if p.Path() == path {
		if n, okay := p.Scope().Lookup(symbol).(*types.TypeName); okay {
			if result, named := n.Type().(*types.Named); named {
				return result
			}
		}

		return nil
	}

	for _, i := range p.Imports() {
		if result := findNamed(i, path, symbol, seen); result != nil {
			return result
		}
	}

	return nil
}
