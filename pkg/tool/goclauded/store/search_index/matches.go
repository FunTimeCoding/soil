package search_index

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/conversation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/hit"
)

func (i *Index) matches(
	x context.Context,
	terms []string,
	kinds []string,
	limit int,
) ([]*conversation.Conversation, error) {
	union, arguments := matched(terms, kinds)
	rows, e := i.database.QueryContext(
		x,
		fmt.Sprintf(
			`WITH matched AS MATERIALIZED (%s),
			complete AS (
				SELECT session, max(turn_time) AS latest, count(DISTINCT row) AS hits
				FROM matched GROUP BY session
				HAVING count(DISTINCT term) = ?
				ORDER BY latest DESC LIMIT ?
			),
			scored AS (
				SELECT m.row, m.session, count(DISTINCT m.term) AS terms, m.turn_time
				FROM matched m JOIN complete c ON c.session = m.session
				GROUP BY m.row
			),
			ranked AS (
				SELECT row, session, terms, turn_time, row_number() OVER (
					PARTITION BY session ORDER BY terms DESC, turn_time DESC
				) AS position
				FROM scored
			)
			SELECT c.session, c.latest, c.hits, b.identifier, b.role, b.kind, b.turn_time, t.body
			FROM ranked r
			JOIN complete c ON c.session = r.session
			JOIN block b ON b.rowid = r.row
			JOIN block_text t ON t.rowid = r.row
			WHERE r.position <= ?
			ORDER BY c.latest DESC, r.session, r.position`,
			union,
		),
		append(arguments, len(terms), limit, constant.SearchSnippetLimit)...,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []*conversation.Conversation
	var current *conversation.Conversation

	for rows.Next() {
		var session, latest, identifier, role, kind, turnTime, body string
		var count int

		if f := rows.Scan(
			&session,
			&latest,
			&count,
			&identifier,
			&role,
			&kind,
			&turnTime,
			&body,
		); f != nil {
			return nil, f
		}

		if current == nil || current.Session != session {
			current = conversation.New(session, latest, count)
			result = append(result, current)
		}

		current.Hits = append(
			current.Hits,
			hit.New(identifier, role, kind, turnTime, snippet(body, terms)),
		)
	}

	return result, rows.Err()
}
