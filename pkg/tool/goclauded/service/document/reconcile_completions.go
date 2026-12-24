package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) ReconcileCompletions(x context.Context) []error {
	if e := s.backfillCompletionSequences(x); e != nil {
		return []error{e}
	}

	documents, f := s.completionDocuments(x)

	if f != nil {
		return []error{f}
	}

	return s.reconcileCollection(
		x,
		constant.CompletionCollection,
		constant.CompletionSourceType,
		documents,
	)
}
