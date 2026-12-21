package event_writer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/task_projection"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
)

type Writer struct {
	store      *store.Store
	reporter   face.Reporter
	run        uint
	projection *task_projection.Projection
	sequence   int
	pending    []byte
}
