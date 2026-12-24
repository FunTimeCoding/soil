package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
	"math"
)

func (s *Store) SearchKeyword(
	x context.Context,
	query string,
	limit int,
	collection string,
	full bool,
	metadata map[string]string,
) ([]result.Search, error) {
	fullTextSearch := BuildFullTextSearchQuery(query)

	if fullTextSearch == "" {
		return nil, nil
	}

	sql := `
		WITH fts_matches AS (
			SELECT rowid, bm25(document_full_text_search, 1.5, 4.0, 1.0) AS bm25_score
			FROM document_full_text_search
			WHERE document_full_text_search MATCH ?
			ORDER BY bm25_score ASC
			LIMIT ?
		)
		SELECT
			d.collection || '/' || d.path AS filepath,
			d.collection,
			d.path,
			d.title,
			d.hash,
			content.body,
			fm.bm25_score
		FROM fts_matches fm
		JOIN document d ON d.identifier = fm.rowid
		JOIN content ON content.hash = d.hash`
	arguments := []any{fullTextSearch, limit * 10}
	joins, joinArguments := metadataJoins(dropSourceType(metadata))

	if joins != "" {
		sql = join.Space(sql, joins)
		arguments = append(arguments, joinArguments...)
	}

	if collection != "" {
		sql = join.Empty(sql, " WHERE d.collection = ?")
		arguments = append(arguments, collection)
	}

	sql = join.Empty(sql, " ORDER BY fm.bm25_score ASC LIMIT ?")
	arguments = append(arguments, limit)
	rows, e := s.database.QueryContext(x, sql, arguments...)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var u []result.Search

	for rows.Next() {
		var r result.Search
		var bm25 float64
		var body string

		if f := rows.Scan(
			&r.FilePath,
			&r.Collection,
			&r.Path,
			&r.Title,
			&r.Hash,
			&body,
			&bm25,
		); f != nil {
			return nil, f
		}

		r.VirtualPath = buildVirtualPath(r.Collection, r.Path)
		description, g := s.ResolveContext(x, r.Collection, r.Path)

		if g != nil {
			return nil, g
		}

		r.Context = description
		r.Score = math.Abs(bm25) / (1 + math.Abs(bm25))
		r.Source = "full_text_search"
		r.ChunkPosition = constant.NoChunkPosition
		snippet, line := ExtractSnippet(body, query, 0)
		r.Snippet = snippet
		r.SnippetLine = line

		if full {
			r.Body = body
		}

		u = append(u, r)
	}

	if e := rows.Err(); e != nil {
		return nil, e
	}

	return u, nil
}
