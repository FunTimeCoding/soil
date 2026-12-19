package value_return

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

func isValueType(
	declared *ast.File,
	name string,
) bool {
	for _, d := range declared.Decls {
		g, okay := d.(*ast.GenDecl)

		if !okay || g.Tok != token.TYPE {
			continue
		}

		for _, spec := range g.Specs {
			t, okay := spec.(*ast.TypeSpec)

			if !okay || t.Name.Name != name {
				continue
			}

			o := t.Doc

			if o == nil && !g.Lparen.IsValid() {
				o = g.Doc
			}

			if o == nil {
				return false
			}

			for _, c := range slices.Backward(o.List) {
				if reason, found := strings.CutPrefix(
					c.Text,
					constant.ValueTypeDirective,
				); found {
					return strings.TrimSpace(reason) != ""
				}
			}

			return false
		}
	}

	return false
}
