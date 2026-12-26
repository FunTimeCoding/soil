package symbol

import (
	"github.com/dave/dst"
	"github.com/dave/dst/dstutil"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/concern_line"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"go/token"
)

func applyFieldChains(
	set *token.FileSet,
	decorations *syntax_decoration.Set,
	sites []*field_chain.Site,
	request *field_chain.Request,
	r *output.Results,
) error {
	files := map[*dst.File]map[dst.Node]*field_chain.Site{}

	for _, s := range sites {
		file, e := decorations.DecorateFile(set, s.Owner, s.File)

		if e != nil {
			return e
		}

		d, e := decorated(set, decorations, s.Owner, s.File, s.Read)

		if e != nil {
			return e
		}

		if files[file] == nil {
			files[file] = map[dst.Node]*field_chain.Site{}
		}

		files[file][d] = s
	}

	for file, reads := range files {
		var failure error
		dstutil.Apply(
			file,
			func(c *dstutil.Cursor) bool {
				s, okay := reads[c.Node()]

				if !okay || failure != nil {
					return true
				}

				read := c.Node().(dst.Expr)
				var arguments []dst.Expr

				for _, source := range request.Arguments {
					a, e := decoratedExpression(source, false, s.Qualifiers)

					if e != nil {
						failure = e

						return false
					}

					arguments = append(arguments, a)
				}

				call := &dst.CallExpr{
					Fun: &dst.SelectorExpr{
						X:   read,
						Sel: dst.NewIdent(request.Method),
					},
					Args: arguments,
				}
				*call.Decorations() = *read.Decorations()
				*read.Decorations() = dst.NodeDecs{}
				c.Replace(call)
				concern_line.Add(
					r,
					set,
					s.Read.Pos(),
					constant.ConcernChained,
					true,
					"%s: chained %s",
					s.Label,
					request.Method,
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
