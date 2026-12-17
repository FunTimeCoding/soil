package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
	"slices"
)

func fuse(
	exclude []string,
	lists ...[]result.Search,
) ([]result.Ranked, map[string]string) {
	scores := map[string]float64{}
	searches := map[string]result.Search{}
	bodies := map[string]string{}

	for _, results := range lists {
		for rank, r := range results {
			scores[r.FilePath] += 1.0 / float64(constant.RrfK+rank+1)
			existing, found := searches[r.FilePath]

			if !found {
				searches[r.FilePath] = r
			} else if r.ChunkPosition >= 0 && existing.ChunkPosition < 0 {
				r.Score = existing.Score
				searches[r.FilePath] = r
			}

			if _, okay := bodies[r.FilePath]; !okay && r.Body != "" {
				bodies[r.FilePath] = r.Body
			}
		}
	}

	excluded := map[string]bool{}

	for _, p := range exclude {
		excluded[p] = true
	}

	s := make([]result.Ranked, 0, len(scores))

	for path, score := range scores {
		r := searches[path]

		if excluded[r.Path] {
			continue
		}

		r.Score = score
		r.Source = constant.HybridMode
		s = append(s, result.Ranked{Search: r, Score: score})
	}

	slices.SortFunc(s, compareRank)

	return s, bodies
}
