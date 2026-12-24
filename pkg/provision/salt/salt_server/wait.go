package salt_server

import "github.com/funtimecoding/soil/pkg/provision/types/salt_command_request"

func (s *Server) wait(
	path string,
	c *salt_command_request.Request,
) {
	s.mutex.Lock()
	held, function, hold, holding := s.held, s.function, s.hold, s.holding
	s.mutex.Unlock()

	if hold == nil || path != held {
		return
	}

	if function != "" && c.Function != function {
		return
	}

	select {
	case holding <- struct{}{}:
	default:
	}

	<-hold
}
