package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Execute(
	x context.Context,
	target string,
	function string,
	arguments []string,
) (string, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (string, error) {
			return s.salt.LocalAsync(y, target, function, arguments)
		},
	)
}
