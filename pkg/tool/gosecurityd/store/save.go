package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
)

func (s *Store) Save(x context.Context, v *flag.Flag) error {
	if e := s.database.WithContext(x).Save(v).Error; e != nil {
		return fmt.Errorf("save flag: %w", e)
	}

	return nil
}
