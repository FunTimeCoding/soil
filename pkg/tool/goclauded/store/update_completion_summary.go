package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) UpdateCompletionSummary(
	x context.Context,
	sessionIdentifier string,
	topic string,
	message string,
) error {
	return s.database.WithContext(x).Model(completion.Stub()).
		Where(
			"session_identifier = ? AND topic = ?",
			sessionIdentifier,
			topic,
		).
		Update(constant.SummaryColumn, message).Error
}
