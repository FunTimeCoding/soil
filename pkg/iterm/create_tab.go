package iterm

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/iterm/session"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) CreateTab() (*session.Session, error) {
	var result *session.Session

	if e := c.requester.Notation(
		request.New(http.MethodPost, "/tabs"),
		&result,
	); e != nil {
		return session.Stub(), fmt.Errorf("create tab: %w", e)
	}

	return result, nil
}
