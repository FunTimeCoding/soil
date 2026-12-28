package projection_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
	"testing"
)

type Tester struct {
	projection *document_projection.Projection
	t          *testing.T
}
