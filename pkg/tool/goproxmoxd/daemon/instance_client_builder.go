package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	proxmoxFace "github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
)

func instanceClientBuilder(
	o *option.Proxmox,
	l *logger.Logger,
	r face.Reporter,
) func(*proxmox_instance.Instance) (*instance_client.Client[proxmoxFace.ProxmoxClient], error) {
	return func(i *proxmox_instance.Instance) (*instance_client.Client[proxmoxFace.ProxmoxClient], error) {
		c, e := o.Hypervisor(i)

		if e != nil {
			return nil, e
		}

		return instance_client.New(
			c,
			peer.New(
				join.Colon(constant.InstancePeer, i.Name),
				i.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
