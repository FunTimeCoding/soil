package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"gorm.io/gorm"
)

func (s *Store) DeleteSystem(x context.Context, v *system.System) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			if e := t.Where(
				map[string]any{"system_identifier": v.Identifier},
			).Delete(installed_package.Stub()).Error; e != nil {
				return fmt.Errorf("delete packages: %w", e)
			}

			if f := t.Delete(v).Error; f != nil {
				return fmt.Errorf("delete system: %w", f)
			}

			return nil
		},
	)
}
