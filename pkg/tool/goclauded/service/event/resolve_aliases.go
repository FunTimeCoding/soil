package event

import "context"

func (s *Service) resolveAliases(x context.Context, sessionIDs map[string]bool) map[string]string {
	result := map[string]string{}

	for identifier := range sessionIDs {
		session, found, e := s.store.FindSession(x, identifier)

		if e != nil || !found {
			continue
		}

		if session.Alias != nil && *session.Alias != "" {
			result[identifier] = *session.Alias
		}
	}

	return result
}
