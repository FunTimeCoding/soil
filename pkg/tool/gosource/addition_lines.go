package gosource

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

func AdditionLines(r client.AdditionResponse) []string {
	result := make([]string, 0, len(r.Concerns))

	for _, c := range r.Concerns {
		switch {
		case c.Line > 0:
			result = append(
				result,
				fmt.Sprintf("%s:%d: %s", c.Path, c.Line, c.Text),
			)
		case c.Path != "":
			result = append(result, fmt.Sprintf("%s: %s", c.Path, c.Text))
		default:
			result = append(result, c.Text)
		}
	}

	return result
}
