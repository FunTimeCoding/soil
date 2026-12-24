package store

import "context"

func (s *Store) InsertEmbedding(
	x context.Context,
	hash string,
	sequence int,
	position int,
	vector []float32,
	now string,
) error {
	return insertEmbeddingRow(
		x,
		s.database,
		s.model,
		hash,
		sequence,
		position,
		vector,
		now,
	)
}
