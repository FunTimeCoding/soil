package document

import (
	"context"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func (s *Service) SessionMetadata(
	x context.Context,
	sessionIdentifier string,
) (string, map[string][]string, error) {
	session, found, e := s.store.FindSession(x, sessionIdentifier)

	if e != nil {
		return "", nil, e
	}

	if !found {
		return "", nil, nil
	}

	name := session.Slug

	if session.Alias != nil && *session.Alias != "" {
		name = *session.Alias
	}

	if name == "" {
		return "", nil, nil
	}

	result := map[string][]string{
		"session_name": {name},
		"session_id":   {sessionIdentifier},
	}

	if !session.StartTime.IsZero() {
		result["date"] = []string{
			session.StartTime.Format(timeConstant.DateYear),
		}
	}

	return name, result, nil
}
