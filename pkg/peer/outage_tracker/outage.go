package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (r *Tracker) Outage(
	name string,
	reason string,
	cause error,
) *outage_edge.Edge {
	if x := r.Fail(name, reason); x != nil {
		return x
	}

	if o := r.lasting(name, cause); o != nil && !r.Claimed() {
		r.reporter.CaptureException(o)
	}

	return nil
}
