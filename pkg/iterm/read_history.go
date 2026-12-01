package iterm

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/iterm/history"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"strconv"
)

func (c *Client) ReadHistory(
	identifier string,
	count int,
) (*history.History, error) {
	var result *history.History

	if e := c.requester.Notation(
		request.Get(fmt.Sprintf("/sessions/%s/history", identifier)).
			WithParameter("count", strconv.Itoa(count)),
		&result,
	); e != nil {
		return history.Stub(), fmt.Errorf("read history: %w", e)
	}

	return result, nil
}
