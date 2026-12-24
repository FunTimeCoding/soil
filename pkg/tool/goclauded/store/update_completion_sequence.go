package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) UpdateCompletionSequence(
	x context.Context,
	identifier uint,
	sequence int,
) error {
	return s.database.WithContext(x).Model(completion.Stub()).Where(
		"identifier = ?",
		identifier,
	).Update(
		"sequence",
		sequence,
	).Error
}
