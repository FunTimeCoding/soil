package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func (s *Service) ShutdownContainer(
	x context.Context,
	instance string,
	identifier int,
	node string,
) (string, error) {
	var name string
	upid, e := guarded(
		context.WithoutCancel(x),
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (string, error) {
			container, f := findContainer(y, c, identifier, node)

			if f != nil {
				return "", f
			}

			task, f := c.ShutdownContainer(y, container)

			if f != nil {
				return "", f
			}

			name = container.Name

			return string(task.UPID), nil
		},
	)

	if e != nil {
		return "", e
	}

	s.recordGuest(
		context.WithoutCancel(x),
		name,
		gonetboxdConstant.StatusOffline,
	)

	return upid, nil
}
