package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/saved"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) ReadBody(
	x context.Context,
	v *selector.Selector,
) (*saved.Saved, error) {
	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	body, f := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (string, error) {
			return s.chromium.Page(t.Identifier).Body(y)
		},
	)

	if f != nil {
		return nil, f
	}

	return s.save(t, "html", []byte(body))
}
