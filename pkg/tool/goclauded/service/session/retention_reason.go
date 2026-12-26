package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) RetentionReason(
	x context.Context,
	r *session.Session,
) (string, error) {
	if _, found := s.cache.Get(r.Identifier); found {
		return "session has a transcript", nil
	}

	if r.TurnCount > 0 {
		return "session has turns", nil
	}

	if r.Lines > 0 {
		return "session has transcript lines", nil
	}

	if r.Alias != nil && *r.Alias != "" {
		return "session has an alias", nil
	}

	if r.Description != "" {
		return "session has a description", nil
	}

	for _, c := range s.emptyChecks() {
		count, e := c.Count(x, r.Identifier)

		if e != nil {
			return "", e
		}

		if count > 0 {
			return c.Message, nil
		}
	}

	return "", nil
}
