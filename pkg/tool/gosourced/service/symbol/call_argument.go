package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"strings"
)

func callArgument(
	set *token.FileSet,
	owner *packages.Package,
	call *ast.CallExpr,
	t *addition.Target,
	enclosing *addition.Target,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
) (string, map[string]string, string) {
	var reasons []string

	for _, expression := range t.Addition.Arguments() {
		if forwards(enclosing, expression, t.Type) {
			return expression, nil, ""
		}

		argument, qualifiers, e := evaluate(
			set,
			owner,
			call.Pos(),
			expression,
			false,
			names,
			explicit,
			index,
		)

		if e != nil {
			reasons = append(
				reasons,
				fmt.Sprintf(
					"argument %s does not resolve here: %s",
					expression,
					e,
				),
			)

			continue
		}

		if !types.AssignableTo(argument, t.Type) {
			reasons = append(
				reasons,
				fmt.Sprintf(
					"argument %s (%s) is not assignable to %s",
					expression,
					argument,
					t.Type,
				),
			)

			continue
		}

		return expression, qualifiers, ""
	}

	return "", nil, strings.Join(reasons, "; ")
}
