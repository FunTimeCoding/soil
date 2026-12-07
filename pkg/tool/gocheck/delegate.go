package gocheck

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

func Delegate(o *option.Check) (*check_result.Result, bool, error) {
	if o.SourceDaemon == nil {
		return nil, false, nil
	}

	c := o.SourceDaemon()
	defer c.Close()
	x := context.Background()

	if c.Reachable(x) != nil {
		return nil, false, nil
	}

	r, e := c.PostCheck(
		x,
		client.CheckRequest{
			Root:       o.Root,
			Fix:        new(o.Fix),
			Fresh:      new(o.Fresh),
			Transcript: new(o.Transcript),
			Paths:      new(o.Paths),
			Comment:    new(o.Comment),
		},
	)

	if not_found.Is(e) {
		return nil, false, nil
	}

	if e != nil {
		return nil, false, e
	}

	return fromResponse(r), true, nil
}
