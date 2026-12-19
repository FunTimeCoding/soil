package connection_supervisor

import "github.com/funtimecoding/soil/pkg/peer/call_outcome"

func (s *Supervisor) count(e error) {
	class := call_outcome.Class(e)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.outcomes[class]++
}
