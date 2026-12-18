package runner

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
)

func (r *Runner) Status() (*status.Status, error) {
	result := status.New()
	result.Pause = r.Paused()
	result.Head = r.CurrentHead()
	result.Queued = len(r.trigger) > 0

	if r.runs == nil {
		return result, nil
	}

	recent, e := r.runs.Recent(1)

	if e != nil {
		return nil, e
	}

	if len(recent) > 0 {
		last := recent[0]
		result.Last = &last
		result.Running = last.Status == constant.StoreStatusRunning
	}

	return result, nil
}
