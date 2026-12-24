package search

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Service) Backfill(x context.Context) []error {
	entries, e := os.ReadDir(s.harbor)

	if e != nil {
		return []error{e}
	}

	var files []os.FileInfo

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(
			entry.Name(),
			soil.NotationLogExtension,
		) {
			continue
		}

		if i, f := entry.Info(); f == nil {
			files = append(files, i)
		}
	}

	slices.SortFunc(
		files,
		func(
			a os.FileInfo,
			b os.FileInfo,
		) int {
			return b.ModTime().Compare(a.ModTime())
		},
	)
	present := map[string]bool{}
	var result []error
	s.searchIndexed.Store(0)
	s.searchTotal.Store(int64(len(files)))

	for _, i := range files {
		if x.Err() != nil {
			return result
		}

		identifier := strings.TrimSuffix(i.Name(), soil.NotationLogExtension)
		present[identifier] = true

		if h := s.search.Append(
			x,
			identifier,
			filepath.Join(s.harbor, i.Name()),
		); h != nil {
			result = append(result, h)
		}

		s.searchIndexed.Add(1)
	}

	indexed, f := s.search.Sessions(x)

	if f != nil {
		return append(result, f)
	}

	for _, identifier := range indexed {
		if !present[identifier] {
			if _, g := s.search.DeleteSession(x, identifier); g != nil {
				return append(result, g)
			}
		}
	}

	return result
}
