package scope

import (
	"context"
	"github.com/chromedp/chromedp"
)

func Attach(target context.Context) error {
	return chromedp.Do(target)
}
