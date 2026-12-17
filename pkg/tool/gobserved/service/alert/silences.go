package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"strings"
)

func (s *Service) Silences(
	x context.Context,
	instance string,
	expired bool,
	filter string,
) ([]*silence.Silence, error) {
	v, e := guarded(
		s,
		x,
		instance,
		func(c face.AlertmanagerClient) ([]*silence.Silence, error) {
			v, e := c.Silences(x, expired)

			if e != nil {
				return nil, e
			}

			return s.matched(x, c, v)
		},
	)

	if e != nil || filter == "" {
		return v, e
	}

	var result []*silence.Silence

	for _, n := range v {
		if strings.Contains(n.Rule, filter) || strings.Contains(n.Match, filter) {
			result = append(result, n)
		}
	}

	return result, nil
}
