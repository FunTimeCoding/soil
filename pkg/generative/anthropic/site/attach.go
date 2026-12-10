package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/site/reader"
	"github.com/funtimecoding/soil/pkg/generative/constant"
)

func Attach(
	x context.Context,
	c *chromium.Client,
) *reader.Reader {
	return reader.New(protocol.New(x, c, constant.AnthropicUsageFragment))
}
