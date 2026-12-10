package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
)

func (s *Service) RollbackContainerSnapshot(
	x context.Context,
	instance string,
	identifier int,
	node string,
	name string,
) (string, error) {
	return guarded(
		context.WithoutCancel(x),
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (string, error) {
			ct, e := findContainer(y, c, identifier, node)

			if e != nil {
				return "", e
			}

			task, e := c.RollbackContainerSnapshot(y, ct, name)

			if e != nil {
				return "", e
			}

			return string(task.UPID), nil
		},
	)
}
