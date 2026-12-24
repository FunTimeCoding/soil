package label

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
)

func (s *Service) Labels(x context.Context, sessionIdentifier string) ([]label.Label, error) {
	rows, e := s.store.Labels(x, sessionIdentifier)

	return group(rows), e
}
