package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Service) Decisions(x context.Context, session string) ([]*decision.Decision, error) {
	return s.store.Decisions(x, session)
}
