package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func argumentShape(e *expression.Expression) string {
	list := argumentList(e)

	if list == "" {
		return ""
	}

	return fmt.Sprintf("(%s)", list)
}
