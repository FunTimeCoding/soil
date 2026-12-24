package store

import (
	"context"
	"path/filepath"
)

func (s *Store) ResolveAbsolutePath(
	x context.Context,
	collection string,
	relativePath string,
) (string, error) {
	base, _, e := s.collectionPath(x, collection)

	if e != nil {
		return "", e
	}

	return filepath.Join(base, relativePath), nil
}
