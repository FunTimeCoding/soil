package concern_overview

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Service) samples(
	x context.Context,
	q string,
) (model.Vector, error) {
	r, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*query_result.Result, error) {
			return s.prometheus.Query(y, q, time.Now())
		},
	)

	if e != nil {
		return nil, fmt.Errorf("query %s: %w", q, e)
	}

	result, okay := r.Value.(model.Vector)

	if !okay {
		return nil, unexpected.Format("query is no vector: %s", q)
	}

	return result, nil
}
