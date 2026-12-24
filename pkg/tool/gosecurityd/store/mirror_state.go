package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score_mirror"
)

func (s *Store) MirrorState(x context.Context) (*score_mirror.Mirror, error) {
	result := score_mirror.Stub()

	if _, e := relational.FindOne(s.database.WithContext(x).Order("id"), result); e != nil {
		return nil, fmt.Errorf("find score mirror: %w", e)
	}

	return result, nil
}
