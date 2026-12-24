package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (s *Service) ReadMessages(x context.Context, identifiers []uint) ([]*message.Message, error) {
	return s.store.IdentifiedMessages(x, identifiers)
}
