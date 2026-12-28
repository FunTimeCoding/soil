package document_projection

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
)

type Projection struct {
	query      face.Client
	guard      *peer.Guard
	collection string
	sourceType string
}
