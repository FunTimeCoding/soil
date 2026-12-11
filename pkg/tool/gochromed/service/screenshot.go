package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/saved"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) Screenshot(
	x context.Context,
	v *selector.Selector,
) (*saved.Saved, error) {
	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	b, f := peer.Guarded(x, s.guard, s.chromium.Page(t.Identifier).Screenshot)

	if f != nil {
		return nil, f
	}

	return s.save(t, "png", b)
}
