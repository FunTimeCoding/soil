package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/saved"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) Download(
	x context.Context,
	v *selector.Selector,
	name string,
) (*saved.Saved, error) {
	t, e := s.resolvePage(x, v)

	if e != nil {
		return nil, e
	}

	if f := s.guard.Attempt(
		x,
		func(y context.Context) error { return s.chromium.Wake(y, t.Identifier) },
	); f != nil {
		return nil, f
	}

	chosen := name

	if chosen == "" {
		chosen = resourceName(t.Locator)
	}

	if chosen == "" {
		return nil, not_found.Format(
			"no name given and none in the tab's URL: %s",
			t.Locator,
		)
	}

	b, g := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]byte, error) {
			return s.chromium.Page(t.Identifier).Resource(y, t.Locator)
		},
	)

	if g != nil {
		return nil, g
	}

	return s.write(t, chosen, b)
}
