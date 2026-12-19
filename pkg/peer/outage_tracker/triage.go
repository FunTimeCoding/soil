package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/errors/absent"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/relayed"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
)

func (r *Tracker) Triage(
	name string,
	e error,
) (*outage_edge.Edge, error) {
	if e == nil {
		return r.Succeed(name), nil
	}

	if suspended.Is(e) {
		return nil, nil
	}

	if absent.Is(e) {
		r.detach(name, e.Error())

		return nil, nil
	}

	if remediable.Is(e) {
		return nil, e
	}

	if f := connection.Classify(e); f != nil {
		return r.Outage(name, f.Reason, e), nil
	}

	if relayed.Is(e) {
		return nil, e
	}

	if unavailable.Is(e) {
		return r.Outage(name, e.Error(), e), nil
	}

	return nil, e
}
