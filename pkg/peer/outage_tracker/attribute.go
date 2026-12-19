package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
)

func (r *Tracker) Attribute(e error) error {
	if e == nil || r.suspension == nil || !r.suspension.Suspended() {
		return e
	}

	if connection.Classify(e) == nil {
		return e
	}

	return suspended.New(e)
}
