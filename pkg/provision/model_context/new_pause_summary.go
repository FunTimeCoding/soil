package model_context

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func NewPauseSummary(p *pause.Pause) *PauseSummary {
	if p == nil {
		return nil
	}

	result := &PauseSummary{
		Reason: p.Reason,
		Start:  p.CreatedAt.Format(timeConstant.DateSecond),
	}

	if p.End != nil {
		result.End = p.End.Format(timeConstant.DateSecond)
	}

	return result
}
