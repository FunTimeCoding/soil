package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score"
)

func (s *Store) Scores(x context.Context) ([]score.Score, error) {
	var result []score.Score

	if e := s.database.WithContext(x).Find(&result).Error; e != nil {
		return nil, fmt.Errorf("list scores: %w", e)
	}

	return result, nil
}
