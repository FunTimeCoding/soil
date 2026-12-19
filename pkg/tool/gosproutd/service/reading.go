package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/target"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/pulse"
)

func (s *Service) Reading(
	session string,
	target *target.Target,
) *pulse.Reading {
	result := pulse.New()
	unpulsed := s.store.UnpulsedInputs(session)
	result.Unpulsed = len(unpulsed)

	for _, v := range unpulsed {
		if v.InputTime == nil {
			continue
		}

		if result.OldestInputTime.IsZero() || v.InputTime.Before(result.OldestInputTime) {
			result.OldestInputTime = *v.InputTime
		}

		if v.InputTime.After(result.NewestInputTime) {
			result.NewestInputTime = *v.InputTime
		}
	}

	result.Closed = target != nil && target.CloseTime != nil

	return result
}
