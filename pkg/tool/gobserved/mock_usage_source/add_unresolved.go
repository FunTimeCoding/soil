package mock_usage_source

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"

func (s *Source) AddUnresolved(v *unresolved.Unresolved) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.unresolved = append(s.unresolved, v)
}
