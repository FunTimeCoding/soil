package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/time/minute"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) sweepCompleteTimeout(x context.Context) []error {
	var result []error
	cutoff := s.clock().Add(-constant.CompleteTimeoutWindow)
	sessions, e := s.store.SweepCompleteTimeout(x, cutoff)

	if e != nil {
		return []error{e}
	}

	for _, v := range sessions {
		if f := s.store.LogEvent(
			x,
			v.Identifier,
			constant.CompleteTimeout,
			v.CallsignValue(),
			nil,
		); f != nil {
			result = append(result, f)
		}

		if f := s.message.PushQueue(
			x,
			v.Identifier,
			v.CallsignValue(),
			constant.QueueTimeout,
			fmt.Sprintf(
				"%s since completing. Removed from roster.",
				minute.Readable(int(constant.CompleteTimeoutWindow.Minutes())),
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
