package session

import "context"

func (s *Service) DeleteHash(x context.Context, identifier string) string {
	r, found, e := s.store.FindSession(x, identifier)

	if e != nil || !found {
		return ""
	}

	return r.DeleteHash()
}
