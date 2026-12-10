package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) ReconcileSummaries(x context.Context) []error {
	return s.reconcileCollection(
		x,
		constant.SummaryCollection,
		constant.SummarySourceType,
		s.summaryDocuments(),
	)
}
