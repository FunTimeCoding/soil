package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func guarded[T any](
	s *Service,
	x context.Context,
	instance string,
	f func(face.AlertmanagerClient) (T, error),
) (T, error) {
	var result T
	p, e := s.pool.Client(instance)

	if e != nil {
		return result, e
	}

	return instance_client.Guarded(
		x,
		p,
		func(_ context.Context, c face.AlertmanagerClient) (T, error) {
			return f(c)
		},
	)
}
