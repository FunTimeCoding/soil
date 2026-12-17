package grant

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

type Grant struct {
	caller  context.Context
	client  face.Client
	session string
	granted bool
	loaded  bool
	failure error
	asks    []string
}
