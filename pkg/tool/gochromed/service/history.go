package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/history"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) History(
	x context.Context,
	v *selector.Selector,
) (*history.Result, error) {
	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(x, s.guard, s.chromium.Page(t.Identifier).History)
}
