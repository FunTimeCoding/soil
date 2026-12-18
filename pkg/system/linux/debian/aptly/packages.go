package aptly

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Packages(x context.Context, repository string) ([]string, error) {
	var result []string

	if e := c.requester.Notation(
		x,
		request.Get(fmt.Sprintf("/api/repos/%s/packages", repository)),
		&result,
	); e != nil {
		return nil, e
	}

	return result, nil
}
