package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Site) clickProfile(x context.Context) {
	s.session.MustClickQuery(x, constant.OpenAIProfileSelector)
}
