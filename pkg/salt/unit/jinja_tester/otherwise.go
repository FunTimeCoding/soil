package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func otherwise(
	n *node.Node,
	indent string,
	inner string,
) []string {
	if len(n.Otherwise) == 0 {
		return nil
	}

	return append(
		[]string{fmt.Sprintf("%selse", indent)},
		outlineLines(n.Otherwise, inner)...,
	)
}
