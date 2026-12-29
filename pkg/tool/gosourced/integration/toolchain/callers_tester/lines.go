package callers_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func Lines(c *result.Callers) []string {
	var lines []string

	for _, m := range c.Methods {
		for _, k := range m.Callers {
			lines = append(
				lines,
				fmt.Sprintf(
					"%s %d: %s %s %s %s %d",
					m.Name,
					m.Total,
					k.Module,
					k.Kind,
					k.Package,
					k.Function,
					k.Count,
				),
			)
		}
	}

	return lines
}
