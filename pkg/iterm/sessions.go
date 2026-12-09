package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/iterm/response"
	"github.com/funtimecoding/soil/pkg/iterm/session"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Sessions(x context.Context) ([]*session.Session, error) {
	var result *response.Sessions

	if e := c.requester.Notation(
		request.Get("/sessions").WithContext(x),
		&result,
	); e != nil {
		return nil, fmt.Errorf("list sessions: %w", e)
	}

	return result.Sessions, nil
}
