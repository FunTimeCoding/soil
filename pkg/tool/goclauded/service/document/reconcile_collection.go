package document

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
)

func (s *Service) reconcileCollection(
	x context.Context,
	p *document_projection.Projection,
	documents []*document_projection.Document,
) []error {
	known := map[string]bool{}

	for _, d := range documents {
		known[documentSession(d.Metadata)] = true
	}

	o := p.Reconcile(
		x,
		documents,
		func(r *client.SearchResult) bool {
			return r.Metadata != nil && known[documentSession(*r.Metadata)]
		},
	)
	s.metric.CountReconcile(p.Collection(), o)

	if o.Complete {
		s.mutex.Lock()
		s.counts[p.Collection()] = o.Pushed + o.Current
		s.mutex.Unlock()
	}

	return o.Failures
}
