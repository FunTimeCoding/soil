package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Release(
	x context.Context,
	sessionIdentifier string,
	name string,
) error {
	if e := s.message.PushQueueBroadcast(
		x,
		constant.QueueSessionRelease,
		fmt.Sprintf("%s released", name),
	); e != nil {
		return e
	}

	y := context.WithoutCancel(x)

	if e := s.store.LogEvent(
		y,
		sessionIdentifier,
		constant.Release,
		name,
		nil,
	); e != nil {
		return e
	}

	return s.store.ReleaseCallsign(y, name)
}
