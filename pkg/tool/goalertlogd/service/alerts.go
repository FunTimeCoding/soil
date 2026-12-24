package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
)

func (s *Service) Alerts(x context.Context, q *record_query.Query) ([]record.Record, error) {
	return s.reader.Records(x, q)
}
