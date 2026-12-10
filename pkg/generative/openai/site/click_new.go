package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"time"
)

func (s *Site) clickNew(x context.Context) {
	n, okay := s.session.MustFindNode(
		x,
		constant.OpenAINewSelector,
		constant.OpenAINewIndex,
	)

	if !okay {
		return
	}

	s.session.MustClickSearch(x, n.FullXPath())
	time.Sleep(1 * time.Second)
}
