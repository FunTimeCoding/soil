package connection_supervisor

import "context"

func (s *Supervisor) serve(y context.Context) error {
	s.mutex.Lock()
	s.serving = true
	s.mutex.Unlock()
	defer func() {
		s.mutex.Lock()
		s.serving = false
		s.mutex.Unlock()
	}()

	return s.connection.Serve(y)
}
