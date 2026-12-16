package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/gazetteer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/place"
	"net"
)

func (s *Service) resolveDependency(
	x context.Context,
	g *gazetteer.Gazetteer,
	host string,
) (*place.Place, bool) {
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
