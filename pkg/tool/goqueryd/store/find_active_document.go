package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) findActiveDocument(
	x context.Context,
	collection string,
	path string,
) (*record.ActiveDocument, error) {
	var d record.ActiveDocument
	e := s.database.QueryRowContext(
		x,
		"SELECT identifier, hash, title FROM document WHERE collection = ? AND path = ?",
		collection,
		path,
	).Scan(&d.Identifier, &d.Hash, &d.Title)

	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}

	if e != nil {
		return nil, e
	}

	return &d, nil
}
