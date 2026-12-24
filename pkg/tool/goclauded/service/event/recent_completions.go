package event

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Service) RecentCompletions(x context.Context) ([]completion.Completion, error) {
	return s.store.RecentCompletions(x)
}
