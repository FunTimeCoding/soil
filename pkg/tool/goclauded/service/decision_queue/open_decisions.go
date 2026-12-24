package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Service) OpenDecisions(x context.Context, frameIdentifier uint) ([]*decision.Decision, error) {
	return s.store.OpenDecisions(x, frameIdentifier)
}
