package protocol

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium/snapshot"
)

func (p *Protocol) Snapshot(x context.Context) ([]*snapshot.Node, error) {
	return run(
		x,
		p,
		func(
			v context.Context,
			t *chromedp.Target,
		) ([]*snapshot.Node, error) {
			return snapshot.Take(v, t)
		},
	)
}
