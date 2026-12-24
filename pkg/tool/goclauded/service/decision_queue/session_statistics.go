package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_statistic"
)

func (s *Service) SessionStatistics(x context.Context) ([]*decision_statistic.Statistic, error) {
	return s.store.DecisionStatistics(x)
}
