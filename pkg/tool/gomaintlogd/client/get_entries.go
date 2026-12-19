package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetEntries(
	x context.Context,
	f *entry_filter.Filter,
) ([]client.EntryResponse, error) {
	s := f.Criteria()
	p := &client.GetEntriesParams{
		System:  s.System,
		Service: s.Service,
		Actor:   s.Actor,
		Limit:   s.Limit,
	}

	if s.Window != nil {
		if t, started := s.Window.Start(); started {
			p.Start = &t
		}

		if t, ended := s.Window.End(); ended {
			p.End = &t
		}
	}

	r, e := c.client.GetEntriesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("entries", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
