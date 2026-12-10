package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (s *Service) pushDocument(
	x context.Context,
	collection string,
	sourceType string,
	path string,
	body string,
	metadata map[string][]string,
) error {
	return s.queryGuard.Attempt(
		x,
		func(y context.Context) error {
			_, e := s.query.PostDocument(
				y,
				client.PostDocumentJSONRequestBody{
					Collection: collection,
					Path:       path,
					Body:       body,
					SourceType: &sourceType,
					Metadata:   &metadata,
				},
			)

			return e
		},
	)
}
