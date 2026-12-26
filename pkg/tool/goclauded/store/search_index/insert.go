package search_index

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index/entry"
)

func insert(
	x context.Context,
	t *sql.Tx,
	n *entry.Entry,
) error {
	r, e := t.ExecContext(
		x,
		"INSERT INTO block (identifier, session, turn, role, kind, turn_time) VALUES (?, ?, ?, ?, ?, ?)",
		n.Identifier,
		n.Session,
		n.Turn,
		n.Role,
		n.Kind,
		n.TurnTime,
	)

	if e != nil {
		return e
	}

	row, f := r.LastInsertId()

	if f != nil {
		return f
	}

	_, g := t.ExecContext(
		x,
		"INSERT INTO block_text (rowid, body) VALUES (?, ?)",
		row,
		n.Body,
	)

	return g
}
