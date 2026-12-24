package model_context

import (
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
)

func NewRunSummary(v *run.Run) *RunSummary {
	return &RunSummary{
		Identifier:          v.Identifier,
		CreateTime:          v.CreateTime.Format(timeConstant.DateSecond),
		Scope:               v.Scope,
		TriggerSource:       v.TriggerSource,
		DurationMillisecond: v.DurationMillisecond,
		Status:              v.Status,
		GitHead:             v.GitHead,
	}
}
