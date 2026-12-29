package link_board

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"time"
)

func (s *Service) queryValue(
	x context.Context,
	q string,
) (string, error) {
	r, e := peer.Guarded(
		x,
		s.prometheusGuard,
		func(y context.Context) (*query_result.Result, error) {
			return s.prometheus.Query(y, q, time.Now())
		},
	)

	if e != nil {
		return constant.PendingValue, fmt.Errorf("query %s: %w", q, e)
	}

	return formatValue(r.Value), nil
}
