package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
)

func (s *Store) Records(x context.Context, q *record_query.Query) ([]record.Record, error) {
	var result []record.Record
	c := q.Criteria()

	switch c.Criterion {
	case constant.HistoryNameCriterion:
		return result, s.database.WithContext(x).
			Where("name = ?", c.Name).
			Order("started_at DESC").
			Find(&result).Error
	case constant.HistoryIdentifiersCriterion:
		if len(c.Identifiers) == 0 {
			return result, nil
		}

		return result, s.database.WithContext(x).
			Where("identifier IN ?", c.Identifiers).
			Order("identifier").
			Find(&result).Error
	case constant.HistoryWindowCriterion:
		d := s.database.WithContext(x)

		if start, started := c.Window.Start(); started {
			d = d.Where("started_at >= ?", start)
		}

		if end, ended := c.Window.End(); ended {
			d = d.Where("started_at < ?", end)
		}

		return result, d.Order("started_at").Find(&result).Error
	default:
		return nil, validation.New(constant.HistoryQueryUnset)
	}
}
