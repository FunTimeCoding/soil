package cruise_reading

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func Read(
	v *session.Session,
	grace time.Duration,
) *Reading {
	result := New()
	result.Grace = grace
	result.Closed = v.CloseTime != nil
	result.StateKnown = v.LastTurnEndTime != nil

	if result.StateKnown {
		result.IdleStartTime = *v.LastTurnEndTime
		result.Idle = v.LastPromptTime == nil || v.LastTurnEndTime.After(
			*v.LastPromptTime,
		)
	}

	return result
}
