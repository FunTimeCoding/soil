package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/power_task"
)

func (s *Service) ShutdownMachine(
	x context.Context,
	instance string,
	identifier int,
	node string,
) (*power_task.Task, error) {
	var name string
	upid, e := guarded(
		context.WithoutCancel(x),
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (string, error) {
			vm, f := findMachine(y, c, identifier, node)

			if f != nil {
				return "", f
			}

			task, f := c.ShutdownMachine(y, vm)

			if f != nil {
				return "", f
			}

			name = vm.Name

			return string(task.UPID), nil
		},
	)

	if e != nil {
		return nil, e
	}

	result := power_task.New(upid)
	s.recordGuest(
		context.WithoutCancel(x),
		name,
		gonetboxdConstant.StatusOffline,
		result,
	)

	return result, nil
}
