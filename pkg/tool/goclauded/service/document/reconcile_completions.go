package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) ReconcileCompletions(x context.Context) []error {
	s.backfillCompletionSequences()

	return s.reconcileCollection(
		x,
		constant.CompletionCollection,
		constant.CompletionSourceType,
		s.completionDocuments(),
	)
}
