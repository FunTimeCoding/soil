package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) Devices(
	x context.Context,
	query string,
) (
	[]*device.Device,
	map[int64][]*label.Label,
	error,
) {
	result, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*device.Device, error) {
			if query != "" {
				return s.client.SearchDevices(y, query)
			}

			return s.client.Devices(y)
		},
	)

	if e != nil {
		return nil, nil, e
	}

	identifiers := make([]int64, 0, len(result))

	for _, d := range result {
		identifiers = append(identifiers, d.Identifier)
	}

	grouped, e := s.store.GroupedLabels(
		x,
		netboxConstant.DeviceAddress,
		identifiers,
	)

	if e != nil {
		return nil, nil, e
	}

	return result, grouped, nil
}
