package document

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (s *Service) PushCompletion(
	x context.Context,
	slug string,
	c *completion.Completion,
	body string,
	metadata map[string][]string,
) error {
	return s.completions.Push(
		x,
		document_projection.NewDocument(
			fmt.Sprintf("%s/%d", slug, c.Sequence),
			body,
			completionMetadata(metadata, c),
		),
	)
}
