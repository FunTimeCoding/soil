package label

import "context"

func (s *Service) AddLabel(
	x context.Context,
	sessionIdentifier string,
	name string,
	target string,
	key string,
	value string,
) (string, error) {
	if r := allowRefusal(key, value); r != nil {
		return "", r
	}

	old, e := s.store.AddLabel(x, sessionIdentifier, key, value)

	if e != nil {
		return "", e
	}

	return s.record(x, sessionIdentifier, name, target, key, old)
}
