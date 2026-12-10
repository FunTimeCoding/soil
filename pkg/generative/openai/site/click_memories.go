package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Site) clickMemories(x context.Context) {
	n, okay := s.session.MustFindNode(x, constant.OpenAIMemoriesSelector, 0)

	if !okay {
		return
	}

	s.session.MustClickSearch(x, n.FullXPath())
}
