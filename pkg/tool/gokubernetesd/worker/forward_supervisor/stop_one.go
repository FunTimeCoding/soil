package forward_supervisor

import "github.com/funtimecoding/soil/pkg/errors/not_found"

func (s *Supervisor) StopOne(identifier string) error {
	s.mutex.Lock()
	f, okay := s.forwards[identifier]
	delete(s.forwards, identifier)
	s.mutex.Unlock()

	if !okay {
		return not_found.New("port forward", identifier)
	}

	f.Stop()

	return nil
}
