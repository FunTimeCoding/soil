package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
)

func (s *Service) Reply(
	x context.Context,
	identifier uint,
	content string,
) (*decision_turn.Turn, error) {
	return s.AddTurn(x, identifier, constant.AuthorUser, content)
}
