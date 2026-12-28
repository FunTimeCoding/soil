package document

import "context"

func (s *Service) ReconcileCompletions(x context.Context) []error {
	if e := s.backfillCompletionSequences(x); e != nil {
		return []error{e}
	}

	documents, f := s.completionDocuments(x)

	if f != nil {
		return []error{f}
	}

	return s.reconcileCollection(x, s.completions, documents)
}
