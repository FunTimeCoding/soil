package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (s *Service) summaryDocuments(x context.Context) ([]*document_projection.Document, error) {
	summaries, e := s.store.ListSummaries(x)

	if e != nil {
		return nil, e
	}

	var result []*document_projection.Document

	for _, m := range summaries {
		name, metadata, f := s.SessionMetadata(x, m.SessionIdentifier)

		if f != nil {
			return nil, f
		}

		if name == "" {
			continue
		}

		result = append(
			result,
			document_projection.NewDocument(name, m.Body, metadata),
		)
	}

	return result, nil
}
