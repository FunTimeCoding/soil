package event_writer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/task_projection"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/store"
)

func New(
	x context.Context,
	s *store.Store,
	r face.Reporter,
	run uint,
) *Writer {
	return &Writer{
		context:    x,
		store:      s,
		reporter:   r,
		run:        run,
		projection: task_projection.New(),
	}
}
