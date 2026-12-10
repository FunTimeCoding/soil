package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListMachines(
	x context.Context,
	instance string,
	node string,
) (proxmox.VirtualMachines, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (proxmox.VirtualMachines, error) {
			nodeNames, e := s.resolveNodeNames(y, c, node)

			if e != nil {
				return nil, e
			}

			var result proxmox.VirtualMachines

			for _, name := range nodeNames {
				n, f := c.Node(y, name)

				if f != nil {
					return nil, f
				}

				machines, f := c.Machines(y, n)

				if f != nil {
					return nil, f
				}

				result = append(result, machines...)
			}

			return result, nil
		},
	)
}
