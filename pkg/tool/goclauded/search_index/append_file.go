package search_index

import (
	"bufio"
	"context"
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"io"
	"os"
)

func (i *Index) appendFile(
	x context.Context,
	session string,
	path string,
) error {
	f, e := os.Open(path)

	if errors.Is(e, os.ErrNotExist) {
		return nil
	}

	if e != nil {
		return e
	}

	defer soilErrors.LogClose(f)
	n, g := f.Stat()

	if g != nil {
		return g
	}

	consumed, turn, h := i.position(x, session)

	if h != nil {
		return h
	}

	if consumed == n.Size() {
		return nil
	}

	if consumed > n.Size() {
		if _, j := i.remove(x, session); j != nil {
			return j
		}

		consumed, turn = 0, ""
	}

	if _, k := f.Seek(consumed, io.SeekStart); k != nil {
		return k
	}

	t, l := i.database.BeginTx(x, nil)

	if l != nil {
		return l
	}

	defer rollback(t)
	r := bufio.NewReader(f)

	for {
		line, m := r.ReadBytes('\n')

		if errors.Is(m, io.EOF) {
			break
		}

		if m != nil {
			return m
		}

		consumed += int64(len(line))
		entries, next := extract(line, session, turn)
		turn = next

		for _, v := range entries {
			if o := insert(x, t, v); o != nil {
				return o
			}
		}
	}

	if _, p := t.ExecContext(
		x,
		`INSERT INTO harbor_file (session, consumed, turn) VALUES (?, ?, ?)
		ON CONFLICT(session) DO UPDATE SET consumed = excluded.consumed, turn = excluded.turn`,
		session,
		consumed,
		turn,
	); p != nil {
		return p
	}

	return t.Commit()
}
