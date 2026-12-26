package symbol

import (
	"github.com/dave/dst"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/token"
)

func decoratedSignature(
	set *token.FileSet,
	decorations *syntax_decoration.Set,
	t *addition.Target,
) (*dst.FuncType, error) {
	if t.Method != nil {
		d, e := decorated(set, decorations, t.Owner, t.File, t.Method)

		if e != nil {
			return nil, e
		}

		return d.(*dst.Field).Type.(*dst.FuncType), nil
	}

	d, e := decorated(set, decorations, t.Owner, t.File, t.Declaration)

	if e != nil {
		return nil, e
	}

	return d.(*dst.FuncDecl).Type, nil
}
