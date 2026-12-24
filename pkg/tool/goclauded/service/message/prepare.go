package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) prepare(
	x context.Context,
	e *queue.Entry,
	d constant.Delivery,
) (bool, error) {
	e.Delivery = d

	if d != constant.DeliveryImmediate {
		return false, nil
	}

	room, f := s.store.ImmediateRoom(
		x,
		e.SessionIdentifier,
		e.Callsign,
		s.clock(),
	)

	if f != nil {
		return false, f
	}

	e.Immediate = room

	if room {
		e.PromoteTime = new(s.clock())
	}

	return room, nil
}
