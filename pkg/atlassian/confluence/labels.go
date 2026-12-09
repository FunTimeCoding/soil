package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) Labels(x context.Context) ([]*response.LabelResult, error) {
	var r *response.Labels

	if e := c.basic.GetV2Path(x, constant.ConfluenceLabel, &r); e != nil {
		return nil, e
	}

	return r.Results, nil
}
