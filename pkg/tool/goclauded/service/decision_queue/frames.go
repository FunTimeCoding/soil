package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
)

func (s *Service) Frames(x context.Context, session string) ([]*decision_frame.Frame, error) {
	return s.store.DecisionFrames(x, session)
}
