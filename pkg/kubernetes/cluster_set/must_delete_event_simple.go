package cluster_set

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (s *Set) MustDeleteEventSimple(x context.Context, v *event.Event) {
	errors.Panic(s.DeleteEventSimple(x, v))
}
