package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/node_sample"
)

func (s *Service) sampleNode(
	x context.Context,
	c face.ProxmoxClient,
	hypervisor string,
	name string,
) *node_sample.NodeSample {
	result := node_sample.New(name)
	n, e := c.Node(x, name)

	if e != nil {
		s.logger.Plain("node %s on %s unavailable: %v", name, hypervisor, e)
		result.UpdatesFailure = e

		return result
	}

	if v, f := c.NodeVersion(x, n); f != nil {
		s.logger.Plain("node %s version unavailable: %v", name, f)
	} else {
		result.Version = v
	}

	result.Updates, result.UpdatesFailure = c.UpdatesPending(x, n)

	if result.UpdatesFailure != nil {
		s.logger.Plain(
			"node %s pending updates unavailable: %v",
			name,
			result.UpdatesFailure,
		)
	}

	return result
}
