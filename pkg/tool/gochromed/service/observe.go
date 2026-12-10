package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/view"
)

func (s *Service) observe(
	x context.Context,
	identifier string,
	p face.ChromiumProtocolClient,
) (*view.View, error) {
	nodes, e := peer.Guarded(x, s.guard, p.Snapshot)

	if e != nil {
		return nil, e
	}

	s.cacheSnapshot(identifier, nodes)

	return view.New(nodes, s.frames(x, identifier)), nil
}
