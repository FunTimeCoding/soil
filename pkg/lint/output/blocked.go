package output

import "github.com/funtimecoding/soil/pkg/lint/concern"

func (r *Results) Blocked() []*concern.Concern {
	var result []*concern.Concern

	for _, c := range r.Entries {
		if c.Blocked() {
			result = append(result, c)
		}
	}

	return result
}
