package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/history"
	"github.com/funtimecoding/soil/pkg/browser/chromium/history/entry"
)

func (p *Protocol) History(x context.Context) (*history.Result, error) {
	h, e := run(x, p, chromedp.NavigationEntries())

	if e != nil {
		return nil, e
	}

	result := history.New(h.CurrentIndex)

	for _, n := range h.Entries {
		result.Entries = append(result.Entries, entry.New(n.Title, n.URL))
	}

	return result, nil
}
