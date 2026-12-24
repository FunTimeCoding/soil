package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) SendPulse(
	x context.Context,
	sessionIdentifier string,
	fromName string,
	body string,
	requested constant.Delivery,
) (bool, error) {
	d, e := delivery(requested, constant.DeliveryQueued)

	if e != nil {
		return false, e
	}

	if fromName == "" {
		if f := entryRefusal(constant.QueuePulse, body); f != nil {
			return false, f
		}
	}

	if e := s.requireSession(x, sessionIdentifier); e != nil {
		return false, e
	}

	var entry *queue.Entry
	delivered := false

	if fromName == "" {
		callsign, g := s.store.SessionCallsign(x, sessionIdentifier)

		if g != nil {
			return false, g
		}

		if callsign != "" {
			entry = queue.New(
				sessionIdentifier,
				callsign,
				constant.QueuePulse,
				body,
			)
			var h error
			delivered, h = s.prepare(x, entry, d)

			if h != nil {
				return false, h
			}
		}
	}

	if i := s.store.SendPulse(
		x,
		sessionIdentifier,
		fromName,
		body,
		entry,
	); i != nil {
		return false, i
	}

	s.notify()

	return delivered, nil
}
