package store

import "context"

func insertContentRow(
	x context.Context,
	d executor,
	hash string,
	content string,
	now string,
) error {
	_, e := d.ExecContext(
		x,
		"INSERT OR IGNORE INTO content (hash, body, create_time) VALUES (?, ?, ?)",
		hash,
		content,
		now,
	)

	return e
}
