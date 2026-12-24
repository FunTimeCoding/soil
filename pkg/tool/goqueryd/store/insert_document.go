package store

import "context"

func (s *Store) InsertDocument(
	x context.Context,
	collection string,
	path string,
	title string,
	hash string,
	now string,
) error {
	return insertDocumentRow(x, s.database, collection, path, title, hash, now)
}
