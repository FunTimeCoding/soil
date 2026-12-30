package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/open_remediation"
	"gorm.io/gorm"
	"slices"
	"time"
)

func (s *Store) PutOpenRemediations(
	x context.Context,
	subjects []string,
	now time.Time,
) (map[string]time.Time, error) {
	result := make(map[string]time.Time, len(subjects))
	e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			clear(result)
			var rows []open_remediation.Remediation

			if f := t.Find(&rows).Error; f != nil {
				return fmt.Errorf("list open remediations: %w", f)
			}

			for i := range rows {
				if slices.Contains(subjects, rows[i].Subject) {
					result[rows[i].Subject] = rows[i].CreateTime

					continue
				}

				if g := t.Delete(&rows[i]).Error; g != nil {
					return fmt.Errorf("delete open remediation: %w", g)
				}
			}

			for _, v := range subjects {
				if _, okay := result[v]; okay {
					continue
				}

				if h := t.Create(open_remediation.New(v, now)).Error; h != nil {
					return fmt.Errorf("create open remediation: %w", h)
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
