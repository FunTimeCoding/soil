package daemon

import "github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"

func (d *Daemon) Overview() *overview.Service {
	return d.overview
}
