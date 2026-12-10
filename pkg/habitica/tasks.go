package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/constant"
	"github.com/funtimecoding/soil/pkg/habitica/task"
	"net/url"
)

func (c *Client) Tasks(
	x context.Context,
	taskType string,
) ([]*task.Task, error) {
	v := url.Values{}

	if taskType != "" {
		v.Set(constant.TypeParameter, taskType)
	}

	var result []*task.Task
	e := c.basic.Get(x, "/tasks/user", v, &result)

	return result, e
}
