package document

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (s *Service) completionDocuments(x context.Context) ([]*document_projection.Document, error) {
	completions, e := s.store.ListCompletions(x)

	if e != nil {
		return nil, e
	}

	var result []*document_projection.Document

	for _, c := range completions {
		slug, metadata, f := s.SessionMetadata(x, c.SessionIdentifier)

		if f != nil {
			return nil, f
		}

		if slug == "" {
			continue
		}

		result = append(
			result,
			document_projection.NewDocument(
				fmt.Sprintf("%s/%d", slug, c.Sequence),
				c.Summary,
				completionMetadata(metadata, &c),
			),
		)
	}

	return result, nil
}
