package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) allEmbeddings(
	x context.Context,
	collection string,
	metadata map[string]string,
) ([]record.EmbeddingCandidate, error) {
	sql := `
		SELECT
			d.collection || '/' || d.path AS filepath,
			d.collection,
			d.path,
			d.title,
			d.hash,
			content.body,
			e.position,
			e.vector
		FROM embedding e
		JOIN document d ON d.hash = e.hash
		JOIN content ON content.hash = d.hash`
	var arguments []any
	joins, joinArguments := metadataJoins(metadata)

	if joins != "" {
		sql = join.Space(sql, joins)
		arguments = append(arguments, joinArguments...)
	}

	if collection != "" {
		sql = join.Empty(sql, " WHERE d.collection = ?")
		arguments = append(arguments, collection)
	}

	rows, e := s.database.QueryContext(x, sql, arguments...)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []record.EmbeddingCandidate

	for rows.Next() {
		var c record.EmbeddingCandidate
		var blob []byte

		if f := rows.Scan(
			&c.FilePath,
			&c.Collection,
			&c.Path,
			&c.Title,
			&c.Hash,
			&c.Body,
			&c.Position,
			&blob,
		); f != nil {
			return nil, f
		}

		c.Vector = decodeVector(blob)
		result = append(result, c)
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	return result, nil
}
