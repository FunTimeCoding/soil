package daemon

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/service"

func (d *Daemon) Service() *service.Service {
	return d.service
}
