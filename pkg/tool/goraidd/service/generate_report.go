package service

import (
	"context"
	"path/filepath"
	"time"
)

func (s *Service) generateReport(
	x context.Context,
	names []string,
	date *time.Time,
) (string, error) {
	s.generation.Lock()
	defer s.generation.Unlock()
	var result string
	e := s.parserGuard.Attempt(
		x,
		func(y context.Context) error {
			r, f := s.parser.PostGenerate(y, s.EliteFiles(names), date)
			result = filepath.Base(r.Path)

			return f
		},
	)

	return result, e
}
