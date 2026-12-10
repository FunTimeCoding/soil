package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/request"
	"github.com/funtimecoding/soil/pkg/habitica/task"
	"github.com/google/uuid"
)

func (c *Client) CreateTask(
	_ context.Context,
	b *request.CreateTaskBody,
) (*task.Task, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	t := task.Stub()
	t.Identifier = uuid.New().String()
	t.Text = b.Text
	t.Type = b.Type
	c.tasks = append(c.tasks, t)

	return t, nil
}
