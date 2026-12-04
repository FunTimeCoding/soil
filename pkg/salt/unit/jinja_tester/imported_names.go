package jinja_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"strings"
)

func importedNames(n *node.Node) string {
	parts := []string{}

	for i, name := range n.Names {
		if n.Aliases[i] == "" {
			parts = append(parts, name)

			continue
		}

		parts = append(parts, fmt.Sprintf("%s as %s", name, n.Aliases[i]))
	}

	return strings.Join(parts, ", ")
}
