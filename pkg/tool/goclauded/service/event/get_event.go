package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Service) GetEvent(x context.Context, identifier uint) (*event.Event, error) {
	return s.store.GetEvent(x, identifier)
}
