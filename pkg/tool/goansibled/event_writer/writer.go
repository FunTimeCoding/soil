package event_writer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/projection"
)

type Writer struct {
	store      *event_store.Store
	reporter   face.Reporter
	run        uint
	projection *projection.Projection
	sequence   int
	pending    []byte
}
