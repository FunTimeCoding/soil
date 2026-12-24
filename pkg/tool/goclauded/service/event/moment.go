package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Moment(
	x context.Context,
	sessionIdentifier string,
	name string,
	line string,
) error {
	if e := s.store.LogEvent(
		x,
		sessionIdentifier,
		constant.Moment,
		name,
		map[string]string{"line": line},
	); e != nil {
		return e
	}

	s.memory.ForwardImpression(x, line, name, s.clock())
	s.notify()

	return nil
}
