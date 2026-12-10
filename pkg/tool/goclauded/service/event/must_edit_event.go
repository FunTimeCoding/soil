package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Service) MustEditEvent(
	x context.Context,
	identifier uint,
	message string,
) *event.Event {
	result, e := s.EditEvent(x, identifier, message)
	errors.PanicOnError(e)

	return result
}
