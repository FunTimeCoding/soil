package propagation_tester

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"slices"
)

func Propagated(r *output.Results) []string {
	var result []string

	for _, c := range r.Entries {
		if c.Key == constant.ConcernPropagated {
			result = append(result, c.Text)
		}
	}

	slices.Sort(result)

	return result
}
