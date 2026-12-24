package label

import "context"

func (s *Service) RemoveLabel(
	x context.Context,
	sessionIdentifier string,
	name string,
	target string,
	key string,
	value string,
) (string, error) {
	old, e := s.store.RemoveLabel(x, sessionIdentifier, key, value)

	if e != nil {
		return "", e
	}

	return s.record(x, sessionIdentifier, name, target, key, old)
}
