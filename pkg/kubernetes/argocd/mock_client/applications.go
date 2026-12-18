package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/argocd/application"
)

func (c *Client) Applications(
	x context.Context,
) ([]*application.Application, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return append([]*application.Application{}, c.applications...), nil
}
