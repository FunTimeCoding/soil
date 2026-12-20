package concern_text

import "github.com/funtimecoding/soil/pkg/lint/concern"

func Unfixed(entries []*concern.Concern) []*concern.Concern {
	var result []*concern.Concern

	for _, c := range entries {
		if !c.Fixed && !c.Planned {
			result = append(result, c)
		}
	}

	return result
}
