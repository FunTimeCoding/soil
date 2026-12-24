package outage_edge

import "github.com/funtimecoding/soil/pkg/peer/constant"

func (e *Edge) Context() map[string]any {
	if e.Unreachable {
		return map[string]any{
			constant.HostKey:   e.Host,
			constant.StateKey:  constant.UnreachableState,
			constant.ReasonKey: e.Reason,
		}
	}

	return map[string]any{
		constant.HostKey:     e.Host,
		constant.StateKey:    constant.ReachableState,
		constant.DurationKey: e.Duration.String(),
	}
}
