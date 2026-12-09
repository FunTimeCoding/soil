package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/types/edit"
)

func (s *Service) EditView(
	x context.Context,
	change *edit.Edit,
) (*view.View, error) {
	if change.Old == "" {
		return nil, validation.New("old_string is required")
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*view.View, error) {
			return s.client.EditView(
				y,
				change.Identifier,
				change.Old,
				change.New,
				change.All,
			)
		},
	)
}
