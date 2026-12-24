package search_index

import "context"

func (i *Index) remove(x context.Context, session string) (int, error) {
	t, e := i.database.BeginTx(x, nil)

	if e != nil {
		return 0, e
	}

	defer rollback(t)
	_, e = t.ExecContext(
		x,
		"DELETE FROM block_text WHERE rowid IN (SELECT rowid FROM block WHERE session = ?)",
		session,
	)

	if e != nil {
		return 0, e
	}

	r, e := t.ExecContext(x, "DELETE FROM block WHERE session = ?", session)

	if e != nil {
		return 0, e
	}

	count, e := r.RowsAffected()

	if e != nil {
		return 0, e
	}

	_, e = t.ExecContext(
		x,
		"DELETE FROM harbor_file WHERE session = ?",
		session,
	)

	if e != nil {
		return 0, e
	}

	return int(count), t.Commit()
}
