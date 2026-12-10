package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
)

func (s *Service) DownloadLocator(
	x context.Context,
	instance string,
	node string,
	storage string,
	content string,
	filename string,
	l string,
) error {
	return s.attempt(
		context.WithoutCancel(x),
		instance,
		func(y context.Context, c face.ProxmoxClient) error {
			n, e := c.Node(y, node)

			if e != nil {
				return e
			}

			st, e := c.Storage(y, n, storage)

			if e != nil {
				return e
			}

			task, e := c.DownloadLocator(y, st, content, filename, l)

			if e != nil {
				return e
			}

			return c.AwaitTask(y, task, 600)
		},
	)
}
