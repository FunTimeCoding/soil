package cleaner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (s *Service) AnswerBlocked(
	x context.Context,
	r *message.Reply,
) error {
	v := response.NewRequestEvent()

	if e := notation.DecodeBytes(r.Parameters, v); e != nil {
		return e
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.ProvideBlank(y, v.Request.Request)
		},
	)
}
