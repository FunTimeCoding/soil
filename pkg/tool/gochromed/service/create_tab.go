package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/state"
)

func (s *Service) CreateTab(
	x context.Context,
	l string,
) (*state.State, error) {
	if l == "" {
		return nil, validation.New("url is required")
	}

	identifier, e := peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (string, error) {
			return s.chromium.CreateTab(y, l)
		},
	)

	if e != nil {
		return nil, e
	}

	if identifier == "" {
		return nil, not_found.Format("browser created no tab for: %s", l)
	}

	t, f := s.resolveTab(x, selector.New(identifier, "", ""))

	if f != nil {
		return nil, f
	}

	return s.tabState(x, t)
}
