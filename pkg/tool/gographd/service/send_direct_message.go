package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"strings"
)

func (s *Service) SendDirectMessage(
	x context.Context,
	user string,
	text string,
	mention []string,
) (*message.Message, error) {
	if strings.TrimSpace(text) == "" {
		return nil, validation.New("message is empty")
	}

	h, e := s.CreateChat(x, []string{user}, "")

	if e != nil {
		return nil, e
	}

	return s.SendChatMessage(
		context.WithoutCancel(x),
		h.Identifier,
		text,
		mention,
	)
}
