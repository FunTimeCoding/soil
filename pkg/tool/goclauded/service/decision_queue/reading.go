package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/batch_reading"
)

func (s *Service) reading(
	x context.Context,
	callsign string,
) (*batch_reading.Reading, *session.Session, error) {
	unpulsed, e := s.store.UnpulsedInputs(x, callsign)

	if e != nil {
		return nil, nil, e
	}

	holder, f := s.store.CallsignSession(x, callsign)

	if f != nil {
		return nil, nil, f
	}

	result := batch_reading.New()
	result.Unpulsed = len(unpulsed)

	for _, v := range unpulsed {
		if v.InputTime == nil {
			continue
		}

		if result.OldestInputTime.IsZero() ||
			v.InputTime.Before(result.OldestInputTime) {
			result.OldestInputTime = *v.InputTime
		}

		if v.InputTime.After(result.NewestInputTime) {
			result.NewestInputTime = *v.InputTime
		}
	}

	result.Closed = holder == nil || holder.CloseTime != nil

	return result, holder, nil
}
