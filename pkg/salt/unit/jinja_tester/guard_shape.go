package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"strings"
)

func guardShape(g *guard.Guard) string {
	switch g.Kind {
	case constant.GuardKindLoop:
		if g.Condition == nil {
			return "loop empty"
		}

		return fmt.Sprintf("for %s", shape(g.Condition))
	case constant.GuardKindMacro:
		return "macro"
	}

	parts := []string{}

	for _, e := range g.Excluded {
		parts = append(parts, fmt.Sprintf("not %s", shape(e)))
	}

	if g.Condition != nil {
		parts = append(parts, shape(g.Condition))
	}

	return strings.Join(parts, " and ")
}
