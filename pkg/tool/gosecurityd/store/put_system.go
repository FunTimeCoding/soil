package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"gorm.io/gorm"
	"slices"
)

func (s *Store) PutSystem(
	x context.Context,
	v *system.System,
	packages []installed_package.Package,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			stored := *v
			rows := slices.Clone(packages)
			var existing system.System
			found, e := relational.FindOne(
				t.Where(map[string]any{"name": stored.Name}),
				&existing,
			)

			if e != nil {
				return fmt.Errorf("find system: %w", e)
			}

			if found {
				stored.Identifier = existing.Identifier
				stored.CreateTime = existing.CreateTime
			}

			if f := t.Save(&stored).Error; f != nil {
				return fmt.Errorf("save system: %w", f)
			}

			if g := t.Where(
				map[string]any{"system_identifier": stored.Identifier},
			).Delete(installed_package.Stub()).Error; g != nil {
				return fmt.Errorf("clear packages: %w", g)
			}

			for i := range rows {
				rows[i].Identifier = 0
				rows[i].SystemIdentifier = stored.Identifier
			}

			if len(rows) == 0 {
				return nil
			}

			if h := t.CreateInBatches(rows, 500).Error; h != nil {
				return fmt.Errorf("save packages: %w", h)
			}

			return nil
		},
	)
}
