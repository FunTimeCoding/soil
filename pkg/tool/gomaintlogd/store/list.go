package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
)

func (s *Store) List(x context.Context, f *entry_filter.Filter) ([]entry.Entry, error) {
	c := f.Criteria()
	q := s.database.WithContext(x).Model(entry.Stub())

	if c.System != nil {
		q = q.Where(map[string]any{"system": *c.System})
	}

	if c.Service != nil {
		q = q.Where(map[string]any{"service": *c.Service})
	}

	if c.Actor != nil {
		q = q.Where(map[string]any{constant.ActorColumn: *c.Actor})
	}

	if c.Window != nil {
		if start, started := c.Window.Start(); started {
			q = q.Where("timestamp >= ?", start)
		}

		if end, ended := c.Window.End(); ended {
			q = q.Where("timestamp < ?", end)
		}
	}

	if c.Limit != nil {
		q = q.Limit(*c.Limit)
	}

	var result []entry.Entry

	if e := q.Order("timestamp DESC").Find(&result).Error; e != nil {
		return nil, fmt.Errorf("list entries: %w", e)
	}

	return result, nil
}
