package document_projection

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
)

func New(
	q face.Client,
	g *peer.Guard,
	collection string,
	sourceType string,
) *Projection {
	return &Projection{
		query:      q,
		guard:      g,
		collection: collection,
		sourceType: sourceType,
	}
}
