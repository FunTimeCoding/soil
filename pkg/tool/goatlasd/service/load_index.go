package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/host_index"
)

func (s *Service) loadIndex(x context.Context) (*host_index.Index, error) {
	var result *host_index.Index
	e := s.netboxGuard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			result, f = host_index.Load(y, s.netbox)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
