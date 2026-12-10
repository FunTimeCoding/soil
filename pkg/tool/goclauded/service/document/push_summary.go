package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) PushSummary(
	x context.Context,
	name string,
	body string,
	metadata map[string][]string,
) error {
	return s.pushDocument(
		x,
		constant.SummaryCollection,
		constant.SummarySourceType,
		name,
		body,
		metadata,
	)
}
