package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustFieldMap(x context.Context) *field_map.Map {
	result, e := c.FieldMap(x)
	errors.PanicOnError(e)

	return result
}
