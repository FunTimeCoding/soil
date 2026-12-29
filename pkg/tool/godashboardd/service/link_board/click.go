package link_board

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) Click(x context.Context, label string) error {
	if !s.labels[label] {
		return validation.New("unknown label: %s", label)
	}

	return s.store.Create(x, label)
}
