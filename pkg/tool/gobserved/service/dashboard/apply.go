package dashboard

import (
	"context"
	"fmt"
	"slices"
)

func (s *Service) Apply(x context.Context) []error {
	if s.applied.Load() || !s.settings.Writes() {
		return nil
	}

	var result []error

	if sources, e := s.sources(x); e != nil {
		result = []error{fmt.Errorf("read datasources: %w", e)}
	} else {
		result = s.write(x, sources)
	}

	if !slices.ContainsFunc(result, unreached) {
		s.applied.Store(true)
	}

	return result
}
