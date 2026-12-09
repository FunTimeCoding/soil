package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustLabels(x context.Context) []*response.LabelResult {
	result, e := c.Labels(x)
	errors.PanicOnError(e)

	return result
}
