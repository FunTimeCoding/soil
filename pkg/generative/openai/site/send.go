package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Site) Send(
	x context.Context,
	t string,
) {
	s.session.MustEnterText(x, constant.OpenAIPromptSelector, t)
}
