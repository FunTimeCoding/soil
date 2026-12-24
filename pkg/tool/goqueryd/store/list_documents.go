package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Store) ListDocuments(
	x context.Context,
	collection string,
	metadata map[string]string,
	limit int,
	offset int,
	full bool,
) ([]result.Search, error) {
	var parts []string
	var arguments []any

	if full {
		parts = append(
			parts,
			`SELECT d.identifier, d.collection, d.path, d.title, d.hash, d.modify_time, c.body
			FROM document d
			JOIN content c ON c.hash = d.hash`,
		)
	} else {
		parts = append(
			parts,
			`SELECT d.identifier, d.collection, d.path, d.title, d.hash, d.modify_time, ''
			FROM document d`,
		)
	}

	joins, joinArguments := metadataJoins(metadata)

	if joins != "" {
		parts = append(parts, joins)
		arguments = append(arguments, joinArguments...)
	}

	parts = append(parts, `WHERE d.collection = ?`)
	arguments = append(arguments, collection)
	parts = append(parts, `ORDER BY d.modify_time DESC`)

	if limit > 0 {
		parts = append(parts, fmt.Sprintf(`LIMIT %d OFFSET %d`, limit, offset))
	}

	rows, e := s.database.QueryContext(x, join.Space(parts...), arguments...)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var u []result.Search
	var identifiers []int

	for rows.Next() {
		var r result.Search
		var identifier int
		var modifyTime string

		if f := rows.Scan(
			&identifier,
			&r.Collection,
			&r.Path,
			&r.Title,
			&r.Hash,
			&modifyTime,
			&r.Body,
		); f != nil {
			return nil, f
		}

		r.VirtualPath = buildVirtualPath(r.Collection, r.Path)
		r.FilePath = join.Empty(r.Collection, stringsConstant.Slash, r.Path)
		r.Source = "list"
		identifiers = append(identifiers, identifier)
		u = append(u, r)
	}

	if e := rows.Err(); e != nil {
		return nil, e
	}

	if f := s.enrichMetadata(x, u, identifiers); f != nil {
		return nil, f
	}

	return u, nil
}
