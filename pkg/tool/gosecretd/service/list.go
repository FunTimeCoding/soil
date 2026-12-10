package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"strings"
)

func (s *Service) List(
	x context.Context,
	path string,
) ([]string, error) {
	path = strings.TrimSuffix(path, constant.Folder)

	if path != "" {
		if e := validatePath(path); e != nil {
			return nil, e
		}
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]string, error) {
			return s.client.List(y, path)
		},
	)
}
