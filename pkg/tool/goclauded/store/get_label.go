package store

import "context"

func (s *Store) GetLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
) ([]string, error) {
	return labelValues(s.database.WithContext(x), sessionIdentifier, key)
}
