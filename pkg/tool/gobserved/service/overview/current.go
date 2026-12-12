package overview

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"

func (s *Service) Current() *overview.Overview {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.current
}
