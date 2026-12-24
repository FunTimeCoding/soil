package store

import "context"

func (s *Store) ActiveDocumentHash(
	x context.Context,
	collection string,
	path string,
) (string, error) {
	d, e := s.findActiveDocument(x, collection, path)

	if e != nil || d == nil {
		return "", e
	}

	return d.Hash, nil
}
