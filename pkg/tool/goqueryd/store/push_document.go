package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
)

func (s *Store) PushDocument(
	x context.Context,
	collection string,
	path string,
	body string,
	metadata map[string][]string,
	now string,
) (bool, error) {
	hash := content_hash.Sum(body)
	fresh := false
	e := s.transact(
		x,
		func(t *sql.Tx) error {
			var active string
			f := t.QueryRowContext(
				x,
				"SELECT hash FROM document WHERE collection = ? AND path = ?",
				collection,
				path,
			).Scan(&active)

			if f != nil && !errors.Is(f, sql.ErrNoRows) {
				return f
			}

			fresh = active != hash

			if fresh {
				if g := insertContentRow(x, t, hash, body, now); g != nil {
					return g
				}

				if h := insertDocumentRow(
					x,
					t,
					collection,
					path,
					ExtractTitle(body, path),
					hash,
					now,
				); h != nil {
					return h
				}
			}

			if len(metadata) == 0 {
				return nil
			}

			return writeMetadata(x, t, collection, path, metadata)
		},
	)

	if e != nil {
		return false, e
	}

	return fresh, nil
}
