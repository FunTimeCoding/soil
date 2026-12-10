package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_record"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
)

func (c *Client) ConfigurationContexts(x context.Context) ([]*configuration_context.Context, error) {
	var result configuration_record.Page

	if e := c.rawRequest(
		x,
		http.MethodGet,
		constant.ConfigurationContextListPath,
		nil,
		&result,
	); e != nil {
		return nil, e
	}

	return configuration_context.NewSlice(result.Results), nil
}
