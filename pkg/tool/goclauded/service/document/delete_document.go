package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (s *Service) deleteDocument(
	x context.Context,
	collection string,
	path string,
) error {
	return s.queryGuard.Attempt(
		x,
		func(y context.Context) error {
			_, e := s.query.DeleteDocument(
				y,
				&client.DeleteDocumentParams{
					Collection: collection,
					Path:       path,
				},
			)

			return e
		},
	)
}
