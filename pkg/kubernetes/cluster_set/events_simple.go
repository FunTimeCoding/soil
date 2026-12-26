package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (s *Set) EventsSimple(
	x context.Context,
	normal bool,
	warning bool,
) ([]*event.Event, error) {
	f := filter.New()

	if warning && !normal {
		return s.Events(x, f, 0, constant.TypeWarning)
	}

	if normal && !warning {
		return s.Events(x, f, 0, constant.TypeNormal)
	}

	return s.Events(x, f, 0, "")
}
