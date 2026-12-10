package service

import (
	"context"
	proxmoxConstant "github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
)

func (s *Service) sampleClient(
	x context.Context,
	c face.ProxmoxClient,
	result *sample.Sample,
) error {
	resources, e := c.ClusterResources(x)

	if e != nil {
		return e
	}

	result.Resources = resources

	for _, r := range resources {
		if r.Type == proxmoxConstant.NodeType {
			result.Nodes = append(
				result.Nodes,
				s.sampleNode(x, c, result.Hypervisor, r.Node),
			)
		}
	}

	result.Unbacked, e = c.GuestsNotInBackup(x)

	return e
}
