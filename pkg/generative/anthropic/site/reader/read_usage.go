package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site/page"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func (s *Reader) ReadUsage(x context.Context) *page.Usage {
	return page.Parse(s.Protocol.MustOuter(x, constant.AnthropicBodyElement))
}
