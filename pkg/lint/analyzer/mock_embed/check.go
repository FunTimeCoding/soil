package mock_embed

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func Check(
	p *packages.Package,
	results *output.Results,
) {
	scope := p.Types.Scope()

	for _, name := range scope.Names() {
		t, okay := scope.Lookup(name).(*types.TypeName)

		if !okay || t.IsAlias() {
			continue
		}

		s, okay := t.Type().Underlying().(*types.Struct)

		if !okay {
			continue
		}

		for f := range s.Fields() {
			if !f.Embedded() || !isMock(p, f.Type()) {
				continue
			}

			results.AddConcern(
				concern.NewPosition(
					"mock_embed",
					fmt.Sprintf(
						"%s embeds %s; a test double gains the capability in its mock rather than being wrapped",
						name,
						types.TypeString(f.Type(), (*types.Package).Name),
					),
					p.Fset.Position(f.Pos()),
				),
			)
		}
	}
}
