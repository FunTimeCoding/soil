package site

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/session"
)

func New(x context.Context) *Site {
	return &Site{session: session.New(x, "chatgpt.com")}
}
