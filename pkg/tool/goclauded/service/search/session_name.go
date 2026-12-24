package search

import "context"

func (s *Service) sessionName(x context.Context, identifier string) string {
	session, found, e := s.store.FindSession(x, identifier)

	if e != nil || !found {
		return ""
	}

	if session.Alias != nil && *session.Alias != "" {
		return *session.Alias
	}

	return session.Slug
}
