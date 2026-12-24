package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/summary_option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/summary_row"
	"time"
)

func (s *Store) Summary(x context.Context, o *summary_option.Option) ([]summary_row.Row, error) {
	selectClause := "tool, COUNT(*) as count"
	groupClause := "tool"

	switch o.Dimension {
	case constant.Surface:
		selectClause = "tool, surface, COUNT(*) as count"
		groupClause = "tool, surface"
	case constant.Kind:
		selectClause = "tool, kind, COUNT(*) as count"
		groupClause = "tool, kind"
	case constant.Outcome:
		selectClause = "tool, outcome, COUNT(*) as count"
		groupClause = "tool, outcome"
	}

	query := s.mapper.WithContext(x).Model(usage_event.Stub()).
		Select(selectClause).
		Group(groupClause).
		Order("count DESC")

	if o.Tool != "" {
		query = query.Where("tool = ?", o.Tool)
	}

	if o.Actor != "" {
		query = query.Where("actor = ?", o.Actor)
	}

	if o.Start != "" {
		t, e := time.Parse(time.RFC3339, o.Start)

		if e == nil {
			query = query.Where("create_time >= ?", t)
		}
	}

	if o.End != "" {
		t, e := time.Parse(time.RFC3339, o.End)

		if e == nil {
			query = query.Where("create_time < ?", t)
		}
	}

	var result []summary_row.Row

	return result, query.Find(&result).Error
}
