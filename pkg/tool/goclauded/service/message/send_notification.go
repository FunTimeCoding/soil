package message

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) SendNotification(
	x context.Context,
	callsign string,
	source string,
	body string,
	requested constant.Delivery,
) (bool, error) {
	d, e := delivery(requested, constant.DeliveryQueued)

	if e != nil {
		return false, e
	}

	if f := entryRefusal(constant.QueueNotification, body); f != nil {
		return false, f
	}

	holder, e := s.store.CallsignSession(x, callsign)

	if e != nil {
		return false, e
	}

	if holder == nil {
		return false, not_found.New(constant.Callsign, callsign)
	}

	entry := queue.New(
		holder.Identifier,
		callsign,
		constant.QueueNotification,
		fmt.Sprintf("%s: %s", source, body),
	)
	delivered, g := s.prepare(x, entry, d)

	if g != nil {
		return false, g
	}

	if h := s.store.SendNotification(
		x,
		holder.Identifier,
		callsign,
		source,
		body,
		entry,
	); h != nil {
		return false, h
	}

	s.notify()

	return delivered, nil
}
