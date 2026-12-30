package daemon

import "github.com/funtimecoding/soil/pkg/service_concern/concern_report"

func (d *Daemon) Concerns() *concern_report.Report {
	return d.concern.Concerns()
}
