package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (s *Service) Reconcile(x context.Context) []error {
	summaries := s.ReconcileSummaries(x)

	for _, e := range summaries {
		if unavailable.Is(e) {
			return []error{e}
		}
	}

	return append(summaries, s.ReconcileCompletions(x)...)
}
