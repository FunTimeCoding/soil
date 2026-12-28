package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/domain/content_hash"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/index"
)

func (s *Store) indexFile(
	x context.Context,
	collection string,
	relative string,
	content string,
	now string,
	r *index.Index,
) error {
	hash := content_hash.Sum(content)
	title := ExtractTitle(content, relative)
	existing, e := s.findActiveDocument(x, collection, relative)

	if e != nil {
		return e
	}

	if existing == nil {
		if f := s.InsertContent(x, hash, content, now); f != nil {
			return f
		}

		if g := s.InsertDocument(
			x,
			collection,
			relative,
			title,
			hash,
			now,
		); g != nil {
			return g
		}

		r.Indexed++

		return nil
	}

	if existing.Hash != hash {
		if h := s.InsertContent(x, hash, content, now); h != nil {
			return h
		}

		if i := s.updateDocument(x, existing.Identifier, title, hash, now); i != nil {
			return i
		}

		r.Updated++

		return nil
	}

	if existing.Title == title {
		r.Unchanged++

		return nil
	}

	if j := s.updateDocumentTitle(x, existing.Identifier, title, now); j != nil {
		return j
	}

	r.Updated++

	return nil
}
