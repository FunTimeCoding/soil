package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/fill"
)

func (s *Service) enter(
	x context.Context,
	tab string,
	r *fill.Fill,
) error {
	w := context.WithoutCancel(x)

	if r.Direct {
		return s.act(
			w,
			tab,
			r.UID,
			constant.DirectScript,
			request.NewText(r.Value),
		)
	}

	if e := s.act(w, tab, r.UID, constant.FocusScript); e != nil {
		return e
	}

	return s.guard.Attempt(
		w,
		func(y context.Context) error {
			return s.client.Type(y, tab, r.Value)
		},
	)
}
