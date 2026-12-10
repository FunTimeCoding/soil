package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
)

func (c *Client) Search(
	x context.Context,
	query string,
) ([]*link.Link, error) {
	var result []*link.Link
	p := 1

	for {
		r, e := c.SearchPage(x, query, p)

		if e != nil {
			return nil, e
		}

		result = append(result, r.Items...)

		if p >= r.LastPage {
			break
		}

		p++
	}

	return result, nil
}
