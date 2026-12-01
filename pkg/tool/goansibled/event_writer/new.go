package event_writer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/projection"
)

func New(
	s *event_store.Store,
	r face.Reporter,
	run uint,
) *Writer {
	return &Writer{
		store:      s,
		reporter:   r,
		run:        run,
		projection: projection.New(),
	}
}
