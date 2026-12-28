package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (s *Service) PushSummary(
	x context.Context,
	name string,
	body string,
	metadata map[string][]string,
) error {
	return s.summaries.Push(
		x,
		document_projection.NewDocument(name, body, metadata),
	)
}
