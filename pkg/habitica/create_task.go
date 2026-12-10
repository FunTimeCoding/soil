package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/request"
	"github.com/funtimecoding/soil/pkg/habitica/task"
)

func (c *Client) CreateTask(
	x context.Context,
	b *request.CreateTaskBody,
) (*task.Task, error) {
	var result *task.Task
	e := c.basic.Post(x, "/tasks/user", nil, b, &result)

	return result, e
}
