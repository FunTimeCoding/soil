package store

import "context"

func insertDocumentRow(
	x context.Context,
	d executor,
	collection string,
	path string,
	title string,
	hash string,
	now string,
) error {
	_, e := d.ExecContext(
		x,
		`INSERT INTO document (collection, path, title, hash, create_time, modify_time)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(collection, path) DO UPDATE SET
			title = excluded.title,
			hash = excluded.hash,
			modify_time = excluded.modify_time`,
		collection,
		path,
		title,
		hash,
		now,
		now,
	)

	return e
}
