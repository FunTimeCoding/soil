package start_time_store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/service_concern/model/concern_start"
	"gorm.io/gorm"
	"slices"
	"time"
)

func (s *Store) Put(
	x context.Context,
	kind string,
	source string,
	subjects []string,
	now time.Time,
) (map[string]time.Time, error) {
	result := make(map[string]time.Time, len(subjects))
	e := relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(t *gorm.DB) error {
			clear(result)
			var rows []concern_start.Start

			if f := t.Where(
				map[string]any{
					constant.KindColumn:   kind,
					constant.SourceColumn: source,
				},
			).Find(&rows).Error; f != nil {
				return fmt.Errorf("list concern starts: %w", f)
			}

			for i := range rows {
				if slices.Contains(subjects, rows[i].Subject) {
					result[rows[i].Subject] = rows[i].StartTime

					continue
				}

				if g := t.Delete(&rows[i]).Error; g != nil {
					return fmt.Errorf("delete concern start: %w", g)
				}
			}

			for _, v := range subjects {
				if _, okay := result[v]; okay {
					continue
				}

				if h := t.Create(
					concern_start.New(kind, source, v, now),
				).Error; h != nil {
					return fmt.Errorf("create concern start: %w", h)
				}

				result[v] = now
			}

			return nil
		},
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
