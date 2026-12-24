package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (s *Store) SearchMemories(
	x context.Context,
	query string,
	limit int,
	memoryType string,
	tag string,
	scope string,
) ([]memory_record.SearchResult, error) {
	var parts []string
	arguments := []any{
		constant.SnippetOpen,
		constant.SnippetClose,
		constant.SnippetEllipsis,
		constant.SnippetTokens,
	}
	parts = append(
		parts,
		`SELECT m.identifier, m.name, m.content, m.description, m.type, m.scope, m.update_time, rank, COALESCE(p.name, ''),
		snippet(memory_full_text_search, -1, ?, ?, ?, ?)
		FROM memory_full_text_search f
		JOIN memory m ON m.identifier = f.rowid
		LEFT JOIN memory p ON p.identifier = m.parent_identifier`,
	)

	if tag != "" {
		parts = append(
			parts,
			`JOIN memory_tag t ON t.memory_identifier = m.identifier AND t.tag = ?`,
		)
		arguments = append(arguments, tag)
	}

	parts = append(
		parts,
		`WHERE memory_full_text_search MATCH ? AND m.is_active = 1`,
	)
	arguments = append(arguments, query)

	if memoryType != "" {
		parts = append(parts, `AND m.type = ?`)
		arguments = append(arguments, memoryType)
	}

	if scope != constant.AllScope {
		parts = append(parts, `AND m.scope = ?`)
		arguments = append(arguments, scope)
	}

	parts = append(parts, fmt.Sprintf(`ORDER BY rank LIMIT %d`, limit))
	rows, e := s.database.QueryContext(x, join.Space(parts...), arguments...)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []memory_record.SearchResult

	for rows.Next() {
		var r memory_record.SearchResult
		e := rows.Scan(
			&r.Identifier,
			&r.Name,
			&r.Content,
			&r.Description,
			&r.Type,
			&r.Scope,
			&r.UpdateTime,
			&r.Rank,
			&r.ParentName,
			&r.Snippet,
		)

		if e != nil {
			return nil, e
		}

		r.Tags = s.memoryTags(x, r.Identifier)
		r.Metadata = s.memoryMetadata(x, r.Identifier)
		result = append(result, r)
	}

	return result, nil
}
