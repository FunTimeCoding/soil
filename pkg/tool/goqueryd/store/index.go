package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/index"
	"strings"
	"time"
)

func (s *Store) Index(x context.Context, collection string) (*index.Index, error) {
	path, pattern, e := s.collectionPath(x, collection)

	if e != nil {
		return nil, e
	}

	files, f := globFiles(path, pattern)

	if f != nil {
		return nil, f
	}

	now := time.Now().UTC().Format(time.RFC3339)
	seen := map[string]bool{}
	r := index.Stub()

	for _, relative := range files {
		b, present, g := readPresent(path, relative)

		if g != nil {
			return nil, g
		}

		if !present {
			continue
		}

		content := string(b)

		if strings.TrimSpace(content) == "" ||
			source.IsGeneratedHeader(content) {
			continue
		}

		seen[relative] = true

		if h := s.indexFile(x, collection, relative, content, now, r); h != nil {
			return nil, h
		}
	}

	active, i := s.activeDocumentPaths(x, collection)

	if i != nil {
		return nil, i
	}

	for _, v := range active {
		if seen[v] {
			continue
		}

		if j := s.removeDocument(x, collection, v); j != nil {
			return nil, j
		}

		r.Removed++
	}

	return r, nil
}
