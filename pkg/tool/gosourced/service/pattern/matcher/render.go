package matcher

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"go/ast"
	"go/printer"
	"strings"
)

func (m *Matcher) render(expression ast.Expr) string {
	var b strings.Builder
	errors.Panic(printer.Fprint(&b, m.set, expression))

	return b.String()
}
