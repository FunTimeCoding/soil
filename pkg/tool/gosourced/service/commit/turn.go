package commit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_grant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"
)

func (s *Service) Turn(x context.Context) (*turn_grant.Grant, error) {
	return s.turns.Take(x, turn_scheduler.Session(x))
}
