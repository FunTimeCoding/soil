package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stored_document"
)

func (s *Service) summaryDocuments(x context.Context) ([]*stored_document.Document, error) {
	summaries, e := s.store.ListSummaries(x)

	if e != nil {
		return nil, e
	}

	var result []*stored_document.Document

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
			stored_document.New(m.SessionIdentifier, name, m.Body, metadata),
		)
	}

	return result, nil
}
