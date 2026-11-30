package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func credentialGuarded[T any](
	s *Service,
	call func(context.Context) (T, error),
) (T, error) {
	return peer.Guarded(context.Background(), s.credentialGuard, call)
}
