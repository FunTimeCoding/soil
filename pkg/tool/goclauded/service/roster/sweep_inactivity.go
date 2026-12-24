package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/time/minute"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) sweepInactivity(x context.Context) []error {
	var result []error
	cutoff := s.clock().Add(-constant.InactivityTimeoutWindow)
	sessions, e := s.store.SweepInactivity(x, cutoff)

	if e != nil {
		return []error{e}
	}

	for _, v := range sessions {
		if f := s.store.LogEvent(
			x,
			v.Identifier,
			constant.InactivityTimeout,
			v.CallsignValue(),
			map[string]string{"topic": v.Topic},
		); f != nil {
			result = append(result, f)
		}

		if f := s.message.PushQueue(
			x,
			v.Identifier,
			v.CallsignValue(),
			constant.QueueTimeout,
			fmt.Sprintf(
				"%s since last turn. Removed from roster. Last topic: %s",
				minute.Readable(int(constant.InactivityTimeoutWindow.Minutes())),
				v.Topic,
			),
		); f != nil {
			result = append(result, f)
		}
	}

	if len(sessions) > 0 {
		s.notify()
	}

	return result
}
