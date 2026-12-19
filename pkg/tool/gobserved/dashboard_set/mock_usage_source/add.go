package mock_usage_source

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"

func (s *Source) Add(v *usage.Usage) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.used = append(s.used, v)
}
