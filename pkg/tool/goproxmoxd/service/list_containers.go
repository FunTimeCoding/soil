package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListContainers(
	x context.Context,
	instance string,
	node string,
) (proxmox.Containers, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (proxmox.Containers, error) {
			nodeNames, e := s.resolveNodeNames(y, c, node)

			if e != nil {
				return nil, e
			}

			var result proxmox.Containers

			for _, name := range nodeNames {
				n, f := c.Node(y, name)

				if f != nil {
					return nil, f
				}

				containers, f := c.Containers(y, n)

				if f != nil {
					return nil, f
				}

				result = append(result, containers...)
			}

			return result, nil
		},
	)
}
