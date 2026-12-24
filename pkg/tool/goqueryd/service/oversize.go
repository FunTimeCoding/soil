package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/types/oversize"
	"sort"
)

func (s *Service) Oversize(x context.Context, collection string) (*oversize.Report, error) {
	documents, e := s.store.DocumentBodies(x, collection)

	if e != nil {
		return oversize.Stub(), e
	}

	result := oversize.New(
		s.reranker.Name(),
		s.reranker.SequenceLength(),
		s.reranker.TokenLimit(),
		s.counter.TokenLimit(),
	)

	for _, d := range documents {
		if f := s.oversizeFile(
			d,
			result.TokenLimit,
			result.EmbedTokenLimit,
		); f != nil {
			result.Files = append(result.Files, f)
		}
	}

	sort.Slice(
		result.Files,
		func(i, j int) bool {
			a, b := result.Files[i], result.Files[j]

			if a.Worst != b.Worst {
				return a.Worst > b.Worst
			}

			if a.Collection != b.Collection {
				return a.Collection < b.Collection
			}

			return a.Path < b.Path
		},
	)

	return result, nil
}
