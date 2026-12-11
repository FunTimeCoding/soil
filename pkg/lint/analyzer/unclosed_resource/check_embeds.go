package unclosed_resource

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/ast"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func checkEmbeds(
	p *packages.Package,
	results *output.Results,
	body *ast.BlockStmt,
	s *Summaries,
	owned map[*types.Var]bool,
) {
	for _, t := range transfers(p, body) {
		if t.Container || t.Field == nil || !t.Field.Embedded() ||
			!s.obligates(t.Field.Type()) ||
			isZeroValue(p, body, t.Value) ||
			builtHere(t.Value) ||
			ownsValue(p, body, s, owned, t.Value) ||
			ownCloseReleases(s, t.Holder, t.Field) {
			continue
		}

		results.AddConcern(
			concern.NewPosition(
				"unclosed_resource",
				fmt.Sprintf(
					"%s embeds %s, which it neither builds nor releases in a Close of its own, so the promoted Close claims an ownership it lacks; hold it in a named field",
					t.Holder.Origin().Obj().Name(),
					types.ExprString(t.Value),
				),
				p.Fset.Position(t.Value.Pos()),
			),
		)
	}
}
