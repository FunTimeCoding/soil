package store

import "context"

func (s *Store) InsertContent(
	x context.Context,
	hash string,
	content string,
	now string,
) error {
	return insertContentRow(x, s.database, hash, content, now)
}
