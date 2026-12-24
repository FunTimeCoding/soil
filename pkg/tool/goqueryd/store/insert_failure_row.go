package store

import "context"

func insertFailureRow(
	x context.Context,
	d executor,
	hash string,
	sequence int,
	position int,
	reason string,
	now string,
) error {
	_, e := d.ExecContext(
		x,
		`INSERT OR REPLACE INTO embedding_failure
		(hash, sequence, position, reason, failed_at)
		VALUES (?, ?, ?, ?, ?)`,
		hash,
		sequence,
		position,
		reason,
		now,
	)

	return e
}
