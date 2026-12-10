package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Site) clickPersonalize(x context.Context) {
	s.session.MustClickQuery(x, constant.OpenAIPersonalizeSelector)
}
