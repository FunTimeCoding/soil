package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) ReconcileSummaries(x context.Context) []error {
	documents, e := s.summaryDocuments(x)

	if e != nil {
		return []error{e}
	}

	return s.reconcileCollection(
		x,
		constant.SummaryCollection,
		constant.SummarySourceType,
		documents,
	)
}
