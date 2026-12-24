package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (s *Service) Decision(x context.Context, identifier uint) (*decision.Decision, error) {
	return s.store.Decision(x, identifier)
}
