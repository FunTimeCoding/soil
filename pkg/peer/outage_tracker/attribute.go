package outage_tracker

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/absent"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
)

func (r *Tracker) Attribute(
	name string,
	e error,
) error {
	f := connection.Classify(e)

	if f == nil {
		return e
	}

	if r.application && f.Refused() {
		return absent.New(fmt.Errorf("%s is not running: %w", name, e))
	}

	if r.suspension == nil || !r.suspension.Suspended() {
		return e
	}

	return suspended.New(e)
}
