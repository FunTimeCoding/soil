package model_context

import "github.com/funtimecoding/soil/pkg/provision/types/status"

func NewStatusSummary(s *status.Status) *StatusSummary {
	result := &StatusSummary{
		Pause:   NewPauseSummary(s.Pause),
		Head:    s.Head,
		Running: s.Running,
		Queued:  s.Queued,
	}

	if s.Last != nil {
		result.Last = NewRunSummary(s.Last)
	}

	return result
}
