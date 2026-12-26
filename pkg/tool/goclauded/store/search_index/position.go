package search_index

import (
	"context"
	"database/sql"
	"errors"
)

func (i *Index) position(x context.Context, session string) (int64, string, error) {
	var consumed int64
	var turn string
	e := i.database.QueryRowContext(
		x,
		"SELECT consumed, turn FROM harbor_file WHERE session = ?",
		session,
	).Scan(&consumed, &turn)

	if errors.Is(e, sql.ErrNoRows) {
		return 0, "", nil
	}

	return consumed, turn, e
}
