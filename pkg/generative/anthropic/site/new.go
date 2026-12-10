package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/session"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site/reader"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func New(x context.Context) *Site {
	s := session.New(x, constant.AnthropicUsageFragment)

	return &Site{Reader: reader.New(s.Protocol), session: s}
}
