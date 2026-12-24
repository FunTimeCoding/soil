package score

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score_mirror"
	nvdScore "github.com/funtimecoding/soil/pkg/vulnerability/national_database/score"
)

func (s *Service) apply(
	x context.Context,
	page []*nvdScore.Score,
	m *score_mirror.Mirror,
) error {
	rows := make([]*score.Score, 0, len(page))

	for _, v := range page {
		rows = append(rows, score.New(v))
	}

	if e := s.store.PutScores(x, rows, m); e != nil {
		return e
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, r := range rows {
		s.scores[r.Identifier] = r
	}

	copied := *m
	s.state = &copied

	if len(rows) > 0 {
		s.generation++
	}

	return nil
}
