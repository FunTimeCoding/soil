package projection_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"strings"
)

func (o *Tester) Reconcile(documents ...*document_projection.Document) *document_projection.Outcome {
	o.t.Helper()

	return o.projection.Reconcile(
		o.t.Context(),
		documents,
		func(r *client.SearchResult) bool {
			return strings.HasPrefix(r.Path, "own/")
		},
	)
}
