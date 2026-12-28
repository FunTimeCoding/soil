package document

import "context"

func (s *Service) ReconcileSummaries(x context.Context) []error {
	documents, e := s.summaryDocuments(x)

	if e != nil {
		return []error{e}
	}

	return s.reconcileCollection(x, s.summaries, documents)
}
