package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
)

func (s *Service) resolveNodeNames(
	x context.Context,
	c face.ProxmoxClient,
	node string,
) ([]string, error) {
	if node != "" {
		return []string{node}, nil
	}

	nodes, e := c.Nodes(x)

	if e != nil {
		return nil, e
	}

	var result []string

	for _, n := range nodes {
		result = append(result, n.Node)
	}

	return result, nil
}
