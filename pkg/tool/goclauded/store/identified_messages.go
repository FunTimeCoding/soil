package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (s *Store) IdentifiedMessages(
	x context.Context,
	identifiers []uint,
) ([]*message.Message, error) {
	var result []*message.Message

	if len(identifiers) == 0 {
		return result, nil
	}

	return result, s.database.WithContext(x).Where(
		"identifier IN ?",
		identifiers,
	).Order(constant.Identifier).Find(&result).Error
}
