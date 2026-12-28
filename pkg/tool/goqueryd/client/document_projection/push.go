package document_projection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (p *Projection) Push(
	x context.Context,
	d *Document,
) error {
	return p.guard.Attempt(
		x,
		func(y context.Context) error {
			_, e := p.query.PostDocument(
				y,
				client.PostDocumentJSONRequestBody{
					Collection: p.collection,
					Path:       d.Path,
					Body:       d.Body,
					SourceType: &p.sourceType,
					Metadata:   &d.Metadata,
				},
			)

			return e
		},
	)
}
