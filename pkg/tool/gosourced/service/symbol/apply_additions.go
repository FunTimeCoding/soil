package symbol

import (
	"github.com/dave/dst"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/token"
)

func applyAdditions(
	set *token.FileSet,
	decorations *syntax_decoration.Set,
	targets []*addition.Target,
	calls []*addition.Call,
	r *output.Results,
) error {
	for _, t := range targets {
		if t.Declaration == nil && t.Method == nil {
			continue
		}

		signature, e := decoratedSignature(set, decorations, t)

		if e != nil {
			return e
		}

		parameterType, f := decoratedExpression(
			t.Addition.Type,
			true,
			t.Qualifiers,
		)

		if f != nil {
			return f
		}

		insertDeclaredParameter(
			signature,
			t.Addition.Position,
			t.Addition.Parameter,
			parameterType,
		)
		concern_line.Add(
			r,
			set,
			t.Function.Pos(),
			constant.ConcernAdded,
			true,
			"%s: added %s %s",
			t.Function.Name(),
			t.Addition.Parameter,
			t.Addition.Type,
		)
	}

	for _, c := range calls {
		d, e := decorated(set, decorations, c.Owner, c.File, c.Call)

		if e != nil {
			return e
		}

		argument, f := decoratedExpression(c.Argument, false, c.Qualifiers)

		if f != nil {
			return f
		}

		insertCallArgument(
			d.(*dst.CallExpr),
			c.Target.Addition.Position,
			argument,
		)
		concern_line.Add(
			r,
			set,
			c.Call.Pos(),
			constant.ConcernAdded,
			true,
			"%s: passed %s",
			c.Target.Function.Name(),
			c.Argument,
		)
	}

	return nil
}
