package browser

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Evaluate(
	x context.Context,
	tab string,
	expression string,
) (json.RawMessage, error) {
	if expression == "" {
		return nil, validation.New("expression is required")
	}

	t, e := s.resolveTab(x, tab)

	if e != nil {
		return nil, e
	}

	s.navigation.Settle(t)

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (json.RawMessage, error) {
			return s.client.Evaluate(y, t, expression)
		},
	)
}
