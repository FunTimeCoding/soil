package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/ssh/face"
)

func (s *Service) shell(
	x context.Context,
	instance string,
) (face.SSHClient, error) {
	c, e := s.shells.Client(instance)

	if e != nil {
		return nil, e
	}

	if f := c.Dial(x); f != nil {
		return nil, f
	}

	return c, nil
}
