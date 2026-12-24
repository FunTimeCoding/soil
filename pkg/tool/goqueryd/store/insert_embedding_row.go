package store

import "context"

func insertEmbeddingRow(
	x context.Context,
	d executor,
	model string,
	hash string,
	sequence int,
	position int,
	vector []float32,
	now string,
) error {
	_, e := d.ExecContext(
		x,
		`INSERT OR REPLACE INTO embedding
		(hash, sequence, position, vector, model, embedded_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		hash,
		sequence,
		position,
		encodeVector(vector),
		model,
		now,
	)

	return e
}
