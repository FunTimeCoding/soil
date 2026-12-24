package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
)

func (s *Service) SampleBluetooth(x context.Context) []error {
	devices, e := s.bluetooth.Devices(x)

	if e != nil {
		s.logger.Structured("system profiler failed", "error", e.Error())

		return nil
	}

	if f := s.recordChanges(x, constant.BluetoothKind, devices); f != nil {
		return []error{f}
	}

	return nil
}
