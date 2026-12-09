package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/iterm/history"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"strconv"
)

func (c *Client) ReadHistory(
	x context.Context,
	identifier string,
	count int,
) (*history.History, error) {
	var result *history.History

	if e := c.requester.Notation(
		request.Get(fmt.Sprintf("/sessions/%s/history", identifier)).
			WithContext(x).
			WithParameter("count", strconv.Itoa(count)),
		&result,
	); e != nil {
		return history.Stub(), fmt.Errorf("read history: %w", e)
	}

	return result, nil
}
