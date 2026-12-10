package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Site) clickCloseMemories(x context.Context) {
	n, okay := s.session.MustFindNode(
		x,
		constant.OpenAICloseMemoriesSelector,
		constant.OpenAICloseMemoriesIndex,
	)

	if !okay {
		return
	}

	s.session.MustClickSearch(x, n.FullXPath())
}
