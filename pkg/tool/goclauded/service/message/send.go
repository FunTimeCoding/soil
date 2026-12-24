package message

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/send_result"
	"strings"
)

func (s *Service) Send(
	x context.Context,
	name string,
	to []string,
	body string,
	requested constant.Delivery,
) (*send_result.Result, error) {
	requested, e := delivery(requested, constant.DeliveryImmediate)

	if e != nil {
		return nil, e
	}

	holders, f := s.recipients(x, name, to)

	if f != nil {
		return nil, f
	}

	d := requested

	if len(to) == 0 {
		d = constant.DeliveryQueued
	}

	formatted := fmt.Sprintf("%s: %s", name, body)
	result := send_result.New(requested, d)
	var entries []*queue.Entry

	for _, h := range holders {
		entry := queue.New(
			h.Identifier,
			h.CallsignValue(),
			constant.QueueMessage,
			formatted,
		)
		delivered, g := s.prepare(x, entry, d)

		if g != nil {
			return nil, g
		}

		if d == constant.DeliveryImmediate && !delivered {
			result.Held = append(result.Held, h.CallsignValue())
		}

		entries = append(entries, entry)
	}

	if _, i := s.store.SendMessage(
		x,
		name,
		strings.Join(to, ", "),
		body,
		entries,
	); i != nil {
		return nil, i
	}

	if len(entries) > 0 {
		s.notify()
	}

	return result, nil
}
