package github

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/github/code"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) SearchCode(
	x context.Context,
	query string,
	a ...any,
) ([]*code.Code, error) {
	if len(a) > 0 {
		query = fmt.Sprintf(query, a...)
	}

	result, _, e := c.client.Search.Code(x, query, nil)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return code.NewSlice(result.CodeResults), nil
}
