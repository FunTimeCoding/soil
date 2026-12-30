package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/model/unreconciled_application"
	"gorm.io/gorm"
	"slices"
	"time"
)

func (s *Store) PutUnreconciledApplications(
	x context.Context,
	cluster string,
	names []string,
	now time.Time,
) (map[string]time.Time, error) {
	result := make(map[string]time.Time, len(names))
	e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			clear(result)
			var rows []unreconciled_application.Application

			if f := t.Where(
				map[string]any{constant.ClusterColumn: cluster},
			).Find(&rows).Error; f != nil {
				return fmt.Errorf("list unreconciled applications: %w", f)
			}

			for i := range rows {
				if slices.Contains(names, rows[i].Name) {
					result[rows[i].Name] = rows[i].CreateTime

					continue
				}

				if g := t.Delete(&rows[i]).Error; g != nil {
					return fmt.Errorf("delete unreconciled application: %w", g)
				}
			}

			for _, n := range names {
				if _, okay := result[n]; okay {
					continue
				}

				if h := t.Create(
					unreconciled_application.New(cluster, n, now),
				).Error; h != nil {
					return fmt.Errorf("create unreconciled application: %w", h)
				}

				result[n] = now
			}

			return nil
		},
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
