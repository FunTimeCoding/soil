package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/view"
)

func (s *Service) Click(
	x context.Context,
	v *selector.Selector,
	uid string,
	snapshot bool,
) (*view.View, error) {
	if uid == "" {
		return nil, validation.New("uid is required")
	}

	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	node, f := s.resolveUID(t.Identifier, uid)

	if f != nil {
		return nil, f
	}

	p := s.chromium.Page(t.Identifier)

	if g := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return p.ClickNode(y, node)
		},
	); g != nil {
		return nil, g
	}

	if !snapshot {
		return view.New(nil, nil), nil
	}

	return s.observe(x, t.Identifier, p)
}
