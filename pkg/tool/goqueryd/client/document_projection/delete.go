package document_projection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (p *Projection) Delete(
	x context.Context,
	path string,
) error {
	return p.guard.Attempt(
		x,
		func(y context.Context) error {
			_, e := p.query.DeleteDocument(
				y,
				&client.DeleteDocumentParams{
					Collection: p.collection,
					Path:       path,
				},
			)

			return e
		},
	)
}
