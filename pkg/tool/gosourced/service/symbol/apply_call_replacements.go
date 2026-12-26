package symbol

import (
	"github.com/dave/dst"
	"github.com/dave/dst/dstutil"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/call_replacement"
	"go/token"
)

func applyCallReplacements(
	set *token.FileSet,
	decorations *syntax_decoration.Set,
	sites []*call_replacement.Site,
	r *output.Results,
) error {
	files := map[*dst.File]map[dst.Node]*call_replacement.Site{}

	for _, s := range sites {
		file, e := decorations.DecorateFile(set, s.Owner, s.File)

		if e != nil {
			return e
		}

		d, e := decorated(set, decorations, s.Owner, s.File, s.Call)

		if e != nil {
			return e
		}

		if files[file] == nil {
			files[file] = map[dst.Node]*call_replacement.Site{}
		}

		files[file][d] = s
	}

	for file, calls := range files {
		var failure error
		dstutil.Apply(
			file,
			func(c *dstutil.Cursor) bool {
				s, okay := calls[c.Node()]

				if !okay || failure != nil {
					return true
				}

				replacement, e := decoratedExpression(
					s.Expression,
					false,
					s.Qualifiers,
				)

				if e != nil {
					failure = e

					return false
				}

				*replacement.Decorations() = *c.Node().Decorations()
				c.Replace(replacement)
				concern_line.Add(
					r,
					set,
					s.Call.Pos(),
					constant.ConcernReplaced,
					true,
					"%s: replaced with %s",
					s.Label,
					s.Expression,
				)

				return false
			},
			nil,
		)

		if failure != nil {
			return failure
		}
	}

	return nil
}
