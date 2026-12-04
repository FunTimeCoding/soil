package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"strings"
)

func argumentList(e *expression.Expression) string {
	parts := shapes(e.Operands[1:])
	parts = append(parts, shapes(e.Keywords)...)

	if e.Spread != nil {
		parts = append(parts, fmt.Sprintf("*%s", shape(e.Spread)))
	}

	if e.KeywordSpread != nil {
		parts = append(parts, fmt.Sprintf("**%s", shape(e.KeywordSpread)))
	}

	return strings.Join(parts, ", ")
}
