package daemon

import "github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"

func (d *Daemon) ConcernTracker() *concern_tracker.Tracker {
	return d.concern.ConcernTracker()
}
