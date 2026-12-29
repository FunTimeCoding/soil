package propagation_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"slices"
)

func Blocked(r *output.Results) []string {
	var result []string

	for _, c := range r.Entries {
		if c.Blocked() {
			result = append(result, c.Text)
		}
	}

	slices.Sort(result)

	return result
}
