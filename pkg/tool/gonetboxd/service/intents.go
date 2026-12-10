package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/intent"
)

func (s *Service) Intents(x context.Context) ([]*intent.Intent, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*intent.Intent, error) {
			devices, e := s.client.Devices(y)

			if e != nil {
				return nil, e
			}

			machines, f := s.client.VirtualMachines(y)

			if f != nil {
				return nil, f
			}

			result := make([]*intent.Intent, 0, len(devices)+len(machines))

			for _, d := range devices {
				result = append(
					result,
					intent.New(constant.DeviceKind, d.Name, d.Status),
				)
			}

			for _, m := range machines {
				result = append(
					result,
					intent.New(constant.MachineKind, m.Name, m.Status),
				)
			}

			return result, nil
		},
	)
}
