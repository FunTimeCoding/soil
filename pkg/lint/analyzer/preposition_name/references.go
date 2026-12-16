package preposition_name

import (
	"go/token"
	"golang.org/x/tools/go/packages"
)

func References(loaded []*packages.Package) map[token.Position]int {
	result := map[token.Position]int{}

	for _, p := range loaded {
		for _, o := range p.TypesInfo.Uses {
			if !o.Pos().IsValid() {
				continue
			}

			at := p.Fset.Position(o.Pos())
			result[token.Position{
				Filename: at.Filename,
				Line:     at.Line,
				Column:   at.Column,
			}]++
		}
	}

	return result
}
