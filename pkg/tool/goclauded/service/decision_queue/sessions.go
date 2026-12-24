package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_session"
)

func (s *Service) Sessions(x context.Context) ([]*decision_session.Session, error) {
	return s.store.DecisionSessions(x)
}
