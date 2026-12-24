package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) SaveEmbeddings(
	x context.Context,
	hash string,
	chunks []record.Chunk,
	now string,
) error {
	return s.transact(
		x,
		func(t *sql.Tx) error {
			for _, c := range chunks {
				if c.Refusal != "" {
					if e := insertFailureRow(
						x,
						t,
						hash,
						c.Sequence,
						c.Position,
						c.Refusal,
						now,
					); e != nil {
						return e
					}

					continue
				}

				if f := insertEmbeddingRow(
					x,
					t,
					s.model,
					hash,
					c.Sequence,
					c.Position,
					c.Vector,
					now,
				); f != nil {
					return f
				}
			}

			return nil
		},
	)
}
