package document

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stored_document"
)

func (s *Service) completionDocuments(x context.Context) ([]*stored_document.Document, error) {
	completions, e := s.store.ListCompletions(x)

	if e != nil {
		return nil, e
	}

	var result []*stored_document.Document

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
			stored_document.New(
				c.SessionIdentifier,
				fmt.Sprintf("%s/%d", slug, c.Sequence),
				c.Summary,
				completionMetadata(metadata, &c),
			),
		)
	}

	return result, nil
}
