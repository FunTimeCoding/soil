package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/inventory_reader"
)

func (s *Service) loadIndex(x context.Context) (*host_index.Index, error) {
	var result *host_index.Index
	e := s.netboxGuard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			result, f = inventory_reader.Read(y, s.netbox)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
