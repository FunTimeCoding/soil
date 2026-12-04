package identity_server

import "github.com/google/uuid"

func (s *Server) Register(redirect string) *Registration {
	s.lock.Lock()
	defer s.lock.Unlock()
	result := &Registration{
		Identifier: uuid.New().String(),
		Secret:     uuid.New().String(),
		Redirect:   redirect,
	}
	s.registrations[result.Identifier] = *result

	return result
}
