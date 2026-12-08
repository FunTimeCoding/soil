package protocol

import (
	"context"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func (p *Protocol) Resource(locator string) ([]byte, error) {
	return run(
		p,
		func(
			o context.Context,
			s *chromedp.Target,
		) ([]byte, error) {
			t, e := cdp.Call(o, s, page.GetResourceTree, cdp.Empty{})

			if e != nil {
				return nil, e
			}

			r, f := cdp.Call(
				o,
				s,
				page.GetResourceContent,
				page.GetResourceContentParams{
					FrameID: t.FrameTree.Frame.ID,
					URL:     locator,
				},
			)

			if f != nil {
				return nil, f
			}

			return r.Content, nil
		},
	)
}
