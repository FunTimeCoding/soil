package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"net"
)

func (s *Service) resolveDependency(
	x context.Context,
	g *host_index.Index,
	host string,
) (*host.Host, bool) {
	if net.ParseIP(host) != nil {
		return g.ResolveAddress(host)
	}

	addresses, e := s.lookup(x, host)

	if e != nil {
		return nil, false
	}

	for _, a := range addresses {
		if p, okay := g.ResolveAddress(a); okay {
			return p, true
		}
	}

	return nil, false
}
