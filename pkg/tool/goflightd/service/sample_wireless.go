package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
)

func (s *Service) SampleWireless(x context.Context) []error {
	readings, e := s.wireless.Readings(x)

	if e != nil {
		s.logger.Structured("wdutil failed", "error", e.Error())

		return nil
	}

	if f := s.recordChanges(x, constant.WirelessKind, readings); f != nil {
		return []error{f}
	}

	return nil
}
