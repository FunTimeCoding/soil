package browser_tester

import (
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (b *Browser) Navigate(l string) {
	b.T.Helper()
	errors.Panic(chromedp.Do(b.Context, chromedp.Navigate(l)))
}
