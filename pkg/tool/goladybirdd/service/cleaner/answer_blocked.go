package cleaner

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (s *Service) AnswerBlocked(r *message.Reply) error {
	v := response.NewRequestEvent()

	if e := notation.DecodeBytes(r.Parameters, v); e != nil {
		return e
	}

	return s.attempt(
		func() error { return s.client.ProvideBlank(v.Request.Request) },
	)
}
