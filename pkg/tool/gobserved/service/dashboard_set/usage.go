package dashboard_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
)

func (s *Set) Usage(
	x context.Context,
	instance string,
) ([]*usage.Usage, []*unresolved.Unresolved) {
	var used []*usage.Usage
	var missed []*unresolved.Unresolved

	for _, name := range s.names {
		u, m := s.services[name].Usage(x)
		missed = append(missed, m...)

		for _, v := range u {
			if v.Instance == instance {
				used = append(used, v)
			}
		}
	}

	return used, missed
}
