package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"sync/atomic"
)

func (p *Protocol) NeedReload(
	x context.Context,
	locator string,
) bool {
	var reached atomic.Bool
	content := resourceContent(locator)
	_, e := runBounded(
		x,
		p,
		constant.ChromiumReloadCheck,
		func(
			o context.Context,
			s *chromedp.Target,
		) ([]byte, error) {
			reached.Store(true)

			return content(o, s)
		},
	)

	return timeout.Is(e) || e != nil && !reached.Load()
}
