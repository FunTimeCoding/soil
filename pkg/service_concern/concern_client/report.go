package concern_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Report(
	x context.Context,
	address string,
) (*concern_report.Report, error) {
	result := concern_report.New()

	if e := c.requester.Notation(
		x,
		request.Absolute(
			locator.New(address).Insecure().Path(constant.Path).String(),
		),
		result,
	); e != nil {
		return nil, e
	}

	return result, nil
}
