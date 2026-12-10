package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/state"
)

func (s *Service) selectedTabState(
	x context.Context,
	v *selector.Selector,
) (*state.Summary, error) {
	t, e := s.resolvePage(x, v)

	if e != nil {
		return nil, e
	}

	one, f := s.tabState(x, t)

	if f != nil {
		return nil, f
	}

	loaded := 0

	if one.Ready == constant.TabStateLoaded {
		loaded = 1
	}

	return state.NewSummary(1, loaded, []*state.State{one}), nil
}
