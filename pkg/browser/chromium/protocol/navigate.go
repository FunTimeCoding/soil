package protocol

import (
	"context"
	"errors"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (p *Protocol) Navigate(
	x context.Context,
	l string,
) error {
	e := p.do(
		x,
		chromedp.Navigate(l),
		chromedp.WaitReady(constant.ChromiumBodySelector),
	)

	if load, okay := errors.AsType[*chromedp.LoadError](e); okay {
		return not_found.Format("page not loaded: %s: %s", l, load.ErrorText)
	}

	return e
}
