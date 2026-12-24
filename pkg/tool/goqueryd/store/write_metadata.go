package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func writeMetadata(
	x context.Context,
	d executor,
	collection string,
	path string,
	metadata map[string][]string,
) error {
	var identifier int
	e := d.QueryRowContext(
		x,
		"SELECT identifier FROM document WHERE collection = ? AND path = ?",
		collection,
		path,
	).Scan(&identifier)

	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}

	if e != nil {
		return e
	}

	if _, f := d.ExecContext(
		x,
		"DELETE FROM document_metadata WHERE document_identifier = ?",
		identifier,
	); f != nil {
		return f
	}

	for key, values := range metadata {
		for _, value := range distinct(values) {
			if _, g := d.ExecContext(
				x,
				"INSERT INTO document_metadata (document_identifier, key, value) VALUES (?, ?, ?)",
				identifier,
				key,
				value,
			); g != nil {
				return g
			}
		}
	}

	return nil
}
