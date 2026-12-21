package task_projection

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"maps"
	"slices"
)

func (p *Projection) Add(e *ansible_event.Event) []*task_result.Result {
	switch e.Kind {
	case constant.EventPlayStart:
		p.play = e.Play.Name

		return nil
	case constant.EventNotifiedTaskStart:
		p.notified[e.Task.Identifier] = true

		return nil
	case constant.EventRunnerOkay,
		constant.EventRunnerFailed,
		constant.EventRunnerSkipped,
		constant.EventRunnerUnreachable:

		if e.Task == nil {
			return nil
		}

		var result []*task_result.Result

		for _, host := range slices.Sorted(maps.Keys(e.Hosts)) {
			result = append(
				result,
				taskRow(
					p.play,
					p.notified[e.Task.Identifier],
					e.Kind,
					e.Task,
					host,
					e.Hosts[host],
				),
			)
		}

		return result
	}

	return nil
}
