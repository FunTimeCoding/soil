package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) rules(
	x context.Context,
	instance string,
) (*rule_list.List, error) {
	p, e := s.prometheus.Client(instance)

	if e != nil {
		return nil, e
	}

	return peer.Guarded(
		x,
		p.Guard(),
		func(y context.Context) (*rule_list.List, error) {
			return p.Client().Rules(y)
		},
	)
}
