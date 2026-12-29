package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
)

func (c *Client) Report(
	x context.Context,
	address string,
) (*concern_report.Report, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Asked = append(c.Asked, address)

	if r, okay := c.reports[address]; okay {
		return r, nil
	}

	return nil, unreachable.Format("%s", address)
}
