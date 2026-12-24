package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
	"strings"
)

func (s *Store) FindDocument(x context.Context, reference string) (*result.Document, bool, error) {
	var collection, path string

	if after, okay := strings.CutPrefix(reference, "qmd://"); okay {
		trimmed := after
		before, after, okay := strings.Cut(trimmed, stringsConstant.Slash)

		if !okay {
			return nil, false, validation.New(
				"reference must be collection/path: %s",
				reference,
			)
		}

		collection = before
		path = after
	} else {
		before, after, okay := strings.Cut(reference, stringsConstant.Slash)

		if !okay {
			return nil, false, validation.New(
				"reference must be collection/path: %s",
				reference,
			)
		}

		collection = before
		path = after
	}

	row := s.database.QueryRowContext(
		x,
		`SELECT d.collection, d.path, d.title, d.hash, c.body
		FROM document d
		JOIN content c ON c.hash = d.hash
		WHERE d.collection = ? AND d.path = ?`,
		collection,
		path,
	)
	var d result.Document
	e := row.Scan(&d.Collection, &d.Path, &d.Title, &d.Hash, &d.Body)

	if e == sql.ErrNoRows {
		return nil, false, nil
	}

	if e != nil {
		return nil, false, e
	}

	d.VirtualPath = buildVirtualPath(d.Collection, d.Path)
	d.FilePath = join.Empty(d.Collection, stringsConstant.Slash, d.Path)
	description, f := s.ResolveContext(x, d.Collection, d.Path)

	if f != nil {
		return nil, false, f
	}

	d.Context = description

	return &d, true, nil
}
