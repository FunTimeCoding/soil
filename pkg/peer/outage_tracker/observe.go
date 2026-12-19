package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (r *Tracker) Observe(
	name string,
	e error,
) *outage_edge.Edge {
	result, refused := r.Triage(name, e)

	if refused != nil {
		return nil
	}

	return result
}
