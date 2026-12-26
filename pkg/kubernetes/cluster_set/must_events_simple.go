package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (s *Set) MustEventsSimple(
	x context.Context,
	normal bool,
	warning bool,
) []*event.Event {
	result, e := s.EventsSimple(x, normal, warning)
	errors.Panic(e)

	return result
}
