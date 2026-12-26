package service

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	proxmoxFace "github.com/funtimecoding/soil/pkg/proxmox/face"
	ssh "github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
)

func New(
	p *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, *instance_client.Client[proxmoxFace.ProxmoxClient]],
	shells *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, ssh.SSHClient],
	i *proxmox_instance.Inventory,
	l *logger.Logger,
	r face.Reporter,
) *Service {
	return &Service{
		inventory: i,
		pool:      p,
		shells:    shells,
		logger:    l,
		reporter:  r,
		notifier:  notifier.New(),
	}
}
