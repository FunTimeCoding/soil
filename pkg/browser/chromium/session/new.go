package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
)

func New(
	x context.Context,
	tab string,
) *Session {
	c := chromium.NewEnvironment()
	c.Start(x)

	if c.MustHostTab(x, tab) == nil {
		c.Close()
		panic(constant.ChromiumTabNotFound)
	}

	return &Session{Protocol: protocol.New(x, c, tab), client: c}
}
