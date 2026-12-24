package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
	"sort"
)

func (s *Store) SearchVector(
	x context.Context,
	query string,
	queryVector []float32,
	limit int,
	collection string,
	full bool,
	metadata map[string]string,
) ([]result.Search, error) {
	candidates, e := s.allEmbeddings(x, collection, dropSourceType(metadata))

	if e != nil {
		return nil, e
	}

	for i := range candidates {
		candidates[i].Distance = cosineDistance(
			queryVector,
			candidates[i].Vector,
		)
	}

	sort.Slice(
		candidates,
		func(i, j int) bool {
			return candidates[i].Distance < candidates[j].Distance
		},
	)
	seen := map[string]bool{}
	var u []result.Search

	for _, c := range candidates {
		if seen[c.FilePath] {
			continue
		}

		seen[c.FilePath] = true
		description, f := s.ResolveContext(x, c.Collection, c.Path)

		if f != nil {
			return nil, f
		}

		r := result.Search{
			VirtualPath:   buildVirtualPath(c.Collection, c.Path),
			FilePath:      c.FilePath,
			Collection:    c.Collection,
			Path:          c.Path,
			Title:         c.Title,
			Hash:          c.Hash,
			Score:         1 - c.Distance,
			Source:        "vec",
			Context:       description,
			ChunkPosition: c.Position,
		}
		snippet, line := ExtractSnippet(c.Body, query, r.ChunkPosition)
		r.Snippet = snippet
		r.SnippetLine = line

		if full {
			r.Body = c.Body
		}

		u = append(u, r)

		if len(u) >= limit {
			break
		}
	}

	return u, nil
}
