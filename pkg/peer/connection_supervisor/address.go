package connection_supervisor

import "github.com/funtimecoding/soil/pkg/face"

func (s *Supervisor) Address() string {
	if a, okay := s.connection.(face.PeerAddress); okay {
		return a.Address()
	}

	return ""
}
