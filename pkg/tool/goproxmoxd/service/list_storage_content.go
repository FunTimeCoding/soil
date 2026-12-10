package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListStorageContent(
	x context.Context,
	instance string,
	node string,
	storage string,
) ([]*proxmox.StorageContent, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) ([]*proxmox.StorageContent, error) {
			n, e := c.Node(y, node)

			if e != nil {
				return nil, e
			}

			s2, e := c.Storage(y, n, storage)

			if e != nil {
				return nil, e
			}

			return c.StorageContent(y, s2)
		},
	)
}
