package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) sweepCallsignRelease(x context.Context) error {
	_, e := s.store.SweepCallsignRelease(
		x,
		s.clock().Add(-constant.CallsignReleaseWindow),
	)

	return e
}
