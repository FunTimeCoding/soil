package mock_usage_source

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
	"slices"
)

func (s *Source) Usage(
	_ context.Context,
	instance string,
) ([]*usage.Usage, []*unresolved.Unresolved) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var result []*usage.Usage

	for _, v := range s.used {
		if v.Instance == instance {
			result = append(result, v)
		}
	}

	return result, slices.Clone(s.unresolved)
}
