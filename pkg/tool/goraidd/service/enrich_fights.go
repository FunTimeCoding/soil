package service

import (
	"context"
	"os"
)

func (s *Service) EnrichFights(x context.Context) []error {
	names, e := s.store.UnenrichedFights(x)

	if e != nil {
		return []error{e}
	}

	var result []error

	for i, report := range s.EliteFiles(names) {
		if x.Err() != nil {
			break
		}

		v, f := os.Stat(report)

		if os.IsNotExist(f) {
			continue
		}

		if f != nil {
			result = append(result, f)

			continue
		}

		if s.unreadable[report].Equal(v.ModTime()) {
			continue
		}

		if g := s.enrichFight(x, names[i], report, v.ModTime()); g != nil {
			result = append(result, g)
		}
	}

	return result
}
