package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
)

func (s *Store) UpdateSummaryBody(
	x context.Context,
	sessionIdentifier string,
	body string,
) error {
	return s.database.WithContext(x).Model(summary.Stub()).
		Where("session_identifier = ?", sessionIdentifier).
		Update(constant.Body, body).Error
}
