package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/index"
	"strings"
	"time"
)

func (s *Store) Index(collection string) *index.Index {
	path, pattern := s.collectionPath(collection)
	now := time.Now().UTC().Format(time.RFC3339)
	seen := map[string]bool{}
	r := index.Stub()

	for _, relative := range globFiles(path, pattern) {
		b, present := readPresent(path, relative)

		if !present {
			continue
		}

		content := string(b)

		if strings.TrimSpace(content) == "" {
			continue
		}

		if source.IsGeneratedHeader(content) {
			continue
		}

		hash := HashContent(content)
		title := ExtractTitle(content, relative)
		seen[relative] = true
		existing := s.findActiveDocument(collection, relative)

		if existing != nil {
			if existing.Hash == hash {
				if existing.Title != title {
					s.updateDocumentTitle(existing.Identifier, title, now)
					r.Updated++
				} else {
					r.Unchanged++
				}
			} else {
				errors.PanicOnError(s.InsertContent(hash, content, now))
				s.updateDocument(existing.Identifier, title, hash, now)
				r.Updated++
			}
		} else {
			errors.PanicOnError(s.InsertContent(hash, content, now))
			errors.PanicOnError(
				s.InsertDocument(collection, relative, title, hash, now),
			)
			r.Indexed++
		}
	}

	for _, active := range s.activeDocumentPaths(collection) {
		if !seen[active] {
			s.removeDocument(collection, active)
			r.Removed++
		}
	}

	return r
}
