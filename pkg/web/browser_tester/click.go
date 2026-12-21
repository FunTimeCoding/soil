package browser_tester

import (
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (b *Browser) Click(selector string) {
	b.T.Helper()
	errors.Panic(chromedp.Do(b.Context, chromedp.Click(selector)))
}
