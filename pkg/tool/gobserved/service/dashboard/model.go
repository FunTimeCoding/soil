package dashboard

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (s *Service) model(
	x context.Context,
	identifier string,
) (*request.Dashboard, error) {
	d, e := s.live(x, identifier)

	if e != nil {
		return nil, e
	}

	var result request.Dashboard

	if f := notation.DecodeBytes(notation.Marshal(d.Model), &result); f != nil {
		return nil, fmt.Errorf("read dashboard model %s: %w", identifier, f)
	}

	return &result, nil
}
